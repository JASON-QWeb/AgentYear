package main

import (
	"bufio"
	"bytes"
	"errors"
	"github.com/klauspost/compress/zstd"
	"github.com/tidwall/gjson"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type jsonValue = gjson.Result

func child(x jsonValue, keys ...string) jsonValue {
	for _, k := range keys {
		v := x.Get(k)
		if v.Exists() && v.Type != gjson.Null {
			return v
		}
	}
	return jsonValue{}
}
func value(x jsonValue, keys ...string) string { return child(x, keys...).String() }
func counters(u jsonValue) (int64, int64, int64, int64) {
	return child(u, "input_tokens", "inputTokens", "prompt_tokens", "promptTokens", "input", "tokensIn", "promptTokenCount").Int(),
		child(u, "output_tokens", "outputTokens", "completion_tokens", "completionTokens", "output", "tokensOut", "candidatesTokenCount").Int(),
		child(u, "cached_input_tokens", "cachedInputTokens", "cache_read_input_tokens", "cacheReadTokens", "cacheRead", "cache.read", "cached", "cachedReadTokens", "cacheReads", "prompt_tokens_details.cached_tokens").Int(),
		child(u, "cache_write_input_tokens", "cacheCreationTokens", "cache_creation_input_tokens", "cacheWriteTokens", "cacheWrite", "cache.write", "cacheWrites", "cache_write_tokens").Int()
}

type session struct {
	log                 *ledger
	source, id, name    string
	promptIDs, usageIDs []string
	sub                 bool
}

func newSession(l *ledger, source, id string) *session {
	return &session{log: l, source: source, id: hash(source, id)}
}
func (s *session) base(kind, key string, at int64) event {
	if key == "" {
		key = num(at)
	}
	return event{Kind: kind, Source: s.source, ID: hash(s.id, kind, key), Thread: s.id, Session: s.id, Model: s.name, At: at}
}
func (s *session) prompt(key string, at int64) {
	if s.sub {
		return
	}
	e := s.base("prompt", key, at)
	s.log.put(e)
	s.promptIDs = append(s.promptIDs, e.ID)
}
func (s *session) usage(key string, at, i, o, c, w int64) {
	if i == 0 && o == 0 {
		return
	}
	e := s.base("usage", key, at)
	// Response identifiers survive native forks and copied session directories.
	if key != "" && (s.source == "claude" || s.source == "muse" || s.source == "copilot" || s.source == "codex" && strings.HasPrefix(key, "resp_")) {
		e.ID = hash(s.source, "usage", key)
	}
	e.Input = i
	e.Output = o
	e.Cached = c
	e.Write = w
	s.log.put(e)
	s.usageIDs = append(s.usageIDs, e.ID)
}
func (s *session) span(key string, start, end int64) {
	if start <= 0 || end <= start {
		return
	}
	e := s.base("turn", key, start)
	e.End = end
	s.log.put(e)
}

// Some clients record the selected model only on the response.
func (s *session) inferModels() {
	byTime := func(ids []string) {
		sort.SliceStable(ids, func(i, j int) bool { return s.log.rows[ids[i]].At < s.log.rows[ids[j]].At })
	}
	byTime(s.promptIDs)
	byTime(s.usageIDs)
	idx := 0
	for pos, id := range s.promptIDs {
		e, ok := s.log.rows[id]
		if !ok || e.Model != "" {
			continue
		}
		for idx < len(s.usageIDs) && s.log.rows[s.usageIDs[idx]].At < e.At {
			idx++
		}
		if idx == len(s.usageIDs) {
			break
		}
		next := s.log.rows[s.usageIDs[idx]]
		if pos+1 < len(s.promptIDs) && next.At >= s.log.rows[s.promptIDs[pos+1]].At {
			continue
		}
		e.Model = next.Model
		s.log.rows[id] = e
	}
}

func (l *ledger) lines(path string, fn func([]byte)) {
	f, err := os.Open(path)
	if err != nil {
		l.warn("日志无法读取")
		return
	}
	defer f.Close()
	var src io.Reader = f
	if strings.HasSuffix(path, ".zst") || strings.HasSuffix(path, ".zstd") {
		z, err := zstd.NewReader(f, zstd.WithDecoderConcurrency(1), zstd.WithDecoderMaxMemory(128<<20))
		if err != nil {
			l.warn("压缩日志无法读取")
			return
		}
		defer z.Close()
		src = z
	}
	r := bufio.NewReaderSize(src, 128<<10)
	var buf []byte
	for len(l.rows) < limit {
		part, err := r.ReadSlice('\n')
		if len(buf)+len(part) > 12<<20 {
			for errors.Is(err, bufio.ErrBufferFull) {
				_, err = r.ReadSlice('\n')
			}
			buf = nil
			l.warn("已跳过超长行")
		} else if errors.Is(err, bufio.ErrBufferFull) {
			buf = append(buf, part...)
			continue
		} else {
			if len(buf) > 0 {
				part = append(buf, part...)
				buf = nil
			}
			b := bytes.TrimSpace(bytes.TrimPrefix(part, []byte{0xef, 0xbb, 0xbf}))
			if len(b) > 0 {
				if b[0] == '{' && b[len(b)-1] == '}' {
					fn(b)
				} else {
					l.warn("不完整的日志行")
				}
			}
		}
		if err != nil {
			if err != io.EOF {
				l.warn("部分日志读取中断")
			}
			return
		}
	}
	l.warn("已达本次读取上限")
}

func (l *ledger) codex(path string) {
	s := newSession(l, "codex", stem(path))
	var started, created int64
	var turn, prior string
	var ledgerSeen, fork, meta bool
	var legacy []int64
	l.lines(path, func(line []byte) {
		// Skip tool output, screenshots and reasoning without decoding their contents.
		kind := gjson.GetBytes(line, "type").Str
		switch kind {
		case "session_meta", "turn_context", "token_usage_record", "event_msg":
		default:
			return
		}
		if kind == "event_msg" {
			switch gjson.GetBytes(line, "payload.type").Str {
			case "item_completed":
				if gjson.GetBytes(line, "payload.item.type").Str != "UserMessage" {
					return
				}
			case "task_started", "task_complete", "turn_aborted", "user_message", "token_count":
			default:
				return
			}
		}
		if !gjson.ValidBytes(line) {
			l.warn("不完整的 Codex 记录")
			return
		}
		x := gjson.ParseBytes(line)
		p := x.Get("payload")
		t := millis(x.Get("timestamp").Str)
		if kind == "session_meta" {
			if meta {
				return
			}
			meta = true
			if id := value(p, "id", "session_id"); id != "" {
				s.id = hash("codex", id)
			}
			created = t
			fork = value(p, "forked_from_id", "forked_from", "source.subagent.thread_spawn.parent_thread_id") != ""
			s.sub = p.Get("source.subagent").Exists() || p.Get("source").Str == "subagent"
			return
		}
		if fork {
			if t < created {
				return
			}
			if kind == "token_usage_record" || p.Get("type").Str == "token_count" {
				if t-created < 1000 {
					created = t
					return
				}
				fork = false
			}
		}
		switch kind {
		case "turn_context":
			s.name = model(p.Get("model").Str)
			return
		case "token_usage_record":
			u := p.Get("usage")
			i, o, c, w := counters(u)
			if i+o <= 0 {
				return
			}
			s.name = pick(model(p.Get("model").Str), s.name)
			s.usage(p.Get("response_id").Str, t, i, o, c, w)
			ledgerSeen = true
			return
		}
		switch p.Get("type").Str {
		case "task_started":
			started = t
			turn = p.Get("turn_id").Str
		case "task_complete", "turn_aborted":
			s.span(turn, started, t)
			started = 0
		case "item_completed":
			s.prompt(p.Get("item.id").Str, t)
		case "user_message":
			legacy = append(legacy, t)
		case "token_count":
			if ledgerSeen {
				return
			}
			info := p.Get("info")
			u := info.Get("last_token_usage")
			if !u.Exists() {
				return
			}
			sig := pick(info.Get("total_token_usage").Raw, u.Raw)
			if sig == prior {
				return
			}
			prior = sig
			i, o, c, w := counters(u)
			s.usage(pick(turn, num(started))+"-"+num(t), t, i, o, c, w)
		}
	})
	if len(s.promptIDs) == 0 {
		for _, at := range legacy {
			s.name = ""
			s.prompt("", at)
		}
	}
	s.inferModels()
}
func stem(path string) string {
	name := filepath.Base(path)
	for _, suffix := range []string{".zstd", ".zst", ".jsonl", ".json", ".db", ".pb"} {
		name = strings.TrimSuffix(name, suffix)
	}
	return name
}
func (l *ledger) transcript(path, source string) {
	if source == "codex" {
		l.codex(path)
		return
	}
	key := stem(path)
	if key == "events" || key == "updates" || key == "session" || strings.HasPrefix(key, "session.v") {
		key = filepath.Base(filepath.Dir(path))
	}
	s := newSession(l, source, key)
	var began int64
	var selected string
	l.lines(path, func(line []byte) {
		if source == "claude" {
			k := gjson.GetBytes(line, "type").Str
			if k != "assistant" && k != "user" {
				return
			}
		}
		if !gjson.ValidBytes(line) {
			l.warn("不完整的日志行")
			return
		}
		x := gjson.ParseBytes(line)
		kind := x.Get("type").Str
		id := value(x, "id", "uuid", "seq", "message.id")
		t := millis(value(x, "timestamp", "time", "createdAt", "recorded_at", "ts", "message.timestamp"))
		if sid := value(x, "sessionId", "session_id", "stream.id", "params.sessionId", "data.usage.accounting.sourceSessionId"); sid != "" {
			s.id = hash(source, sid)
		}
		if kind == "session" {
			if id != "" {
				s.id = hash(source, id)
			}
			s.sub = x.Get("delegationDepth").Int() > 0
			return
		}
		switch source {
		case "codebuddy":
			if kind != "message" || x.Get("providerData.skipRun").Bool() || x.Get("isMeta").Bool() {
				return
			}
			switch x.Get("role").Str {
			case "user":
				if !userText(x.Get("content")) {
					return
				}
				s.name = model(x.Get("providerData.model").Str)
				s.prompt(id, t)
			case "assistant":
				s.name = model(value(x, "providerData.model", "model"))
				i, o, c, w := counters(child(x, "usage", "providerData.usage", "providerData.tokenUsage"))
				s.usage(id, t, i, o, c, w)
				if s.name != "" && len(s.promptIDs) > 0 {
					k := s.promptIDs[len(s.promptIDs)-1]
					if e, ok := l.rows[k]; ok && e.Model == "" {
						e.Model = s.name
						l.rows[k] = e
					}
				}
			}
		case "claude", "qoder":
			if source == "qoder" {
				if kind == "runtime-config" {
					selected = model(x.Get("model").Str)
					return
				}
				if kind != "user" && kind != "assistant" {
					return
				}
			}
			if kind == "user" {
				if x.Get("isMeta").Bool() || x.Get("isCompactSummary").Bool() || x.Get("isSidechain").Bool() || x.Get("toolUseResult").Exists() {
					return
				}
				content := x.Get("message.content")
				if source == "qoder" && content.IsArray() {
					content = content.Get(`#(type=="text").text`)
				}
				if content.IsArray() && content.Get("0.type").Str != "text" {
					return
				}
				text := strings.TrimSpace(pick(content.Str, content.Get("0.text").Str))
				if text == "" || strings.HasPrefix(text, "/") || strings.HasPrefix(text, "<wake") || strings.HasPrefix(text, "<command-") || strings.HasPrefix(text, "<local-command") || strings.HasPrefix(text, "<task-notification") {
					return
				}
				s.name = selected
				s.prompt(id, t)
			} else if x.Get("message.model").Str != "<synthetic>" {
				s.name = pick(model(x.Get("message.model").Str), selected)
				i, o, c, w := counters(x.Get("message.usage"))
				mid, req := x.Get("message.id").Str, x.Get("requestId").Str
				if mid != "" || req != "" {
					id = mid + ":" + req
				} else {
					id = s.id + ":" + pick(id, num(t))
				}
				s.usage(id, t, i+c+w, o, c, w)
			}
		case "openclaw":
			if kind == "message" && x.Get("message.role").Str == "user" && !userText(x.Get("message.content")) {
				return
			}
			if kind == "message" {
				s.message(x.Get("message"), id, t)
			}
		case "deepseek":
			if op := x.Get("surfaceOp").Str; op != "" && op != "append" {
				return
			}
			switch kind {
			case "model/selection", "request/context":
				s.name = model(value(x, "data.model", "data.modelId"))
				return
			case "user/message":
				if x.Get("data.source.kind").Str == "user" {
					s.prompt(id, t)
				}
				return
			case "assistant/message":
				s.name = pick(model(value(x, "data.message.model", "data.model")), s.name, "deepseek")
				i, o, c, w := counters(x.Get("data.usage"))
				if x.Get("data.usage.totalTokens").Int() != i+o {
					i += c + w
				}
				s.usage(id, t, i, o, c, w)
				return
			case "turn/start":
				began = t
				return
			case "turn/end":
				s.span(id, began, t)
				began = 0
				return
			case "session/end-seed":
				if x.Get("data.inherited").Bool() {
					for _, ids := range [][]string{s.promptIDs, s.usageIDs} {
						for _, key := range ids {
							delete(l.rows, key)
						}
					}
					s.promptIDs = nil
					s.usageIDs = nil
				}
				return
			default:
				s.message(x, id, t)
			}
		case "copilot":
			switch kind {
			case "user.message":
				s.name = ""
				s.prompt(id, t)
			case "session.usage_record":
				u := x.Get("data.usage")
				s.name = model(u.Get("model").Str)
				i, o, c, w := counters(u)
				s.usage(id, t, i, o, c, w)
			case "assistant.turn_start":
				began = t
			case "assistant.turn_end":
				s.span(id, began, t)
				began = 0
			}
		case "muse":
			kind = x.Get("payload.event.kind").Str
			if kind == "model_completed" || kind == "automated_review_completed" {
				s.name = model(value(x, "payload.event.model.model_id", "payload.event.model"))
				i, o, c, w := counters(x.Get("payload.event.usage"))
				s.usage(pick(x.Get("payload.source_run_record_id").Str, id), t, i, o, c, w)
			}
		case "grok":
			if x.Get("params.update.sessionUpdate").Str == "turn_completed" {
				u := x.Get("params.update.usage")
				if a := x.Get("params._meta.agentTimestampMs").Int(); a > 0 {
					t = a
				}
				if u.Get("modelUsage").IsObject() {
					u.Get("modelUsage").ForEach(func(k, v jsonValue) bool {
						s.name = model(k.Str)
						i, o, c, w := counters(v)
						s.usage(k.Str+num(t), t, i, o, c, w)
						return true
					})
				} else {
					s.name = "grok"
					i, o, c, w := counters(u)
					s.usage(id, t, i, o, c, w)
				}
			}
		default:
			s.message(x, id, t)
		}
	})
	s.inferModels()
}
func (s *session) message(x jsonValue, id string, t int64) {
	role := strings.ToLower(value(x, "role", "message.role", "type", "author.role"))
	if x.Get("isMeta").Bool() || x.Get("synthetic").Bool() {
		return
	}
	name := model(value(x, "modelID", "message.model", "model.id", "model", "modelId", "modelName"))
	if role == "user" || role == "human" || role == "request" || role == "prompt" {
		s.name = name
		s.prompt(id, t)
		return
	}
	if role != "assistant" && role != "gemini" && role != "model" && role != "usage" && role != "ai" && role != "response" {
		return
	}
	u := child(x, "usage", "tokens", "message.usage", "usageMetadata", "tokenUsage")
	s.name = name
	i, o, c, w := counters(u)
	if s.source == "pi" || s.source == "openclaw" || u.Get("cache_read_input_tokens").Exists() {
		i += c + w
	}
	if s.source == "gemini" {
		o += u.Get("thoughts").Int() + u.Get("tool").Int()
	}
	s.usage(id, t, i, o, c, w)
}

func (l *ledger) history(path, source string) {
	l.lines(path, func(b []byte) {
		x := gjson.ParseBytes(b)
		sid := value(x, "session_id", "sessionId")
		if sid == "" || strings.HasPrefix(strings.TrimSpace(value(x, "display", "text")), "/") {
			return
		}
		t := millis(value(x, "ts", "timestamp"))
		s := newSession(l, source, sid)
		l.put(s.base("history", "", t))
	})
}

// Ignore tool results and empty user envelopes.
func userText(content jsonValue) bool {
	if content.Type == gjson.String {
		return strings.TrimSpace(content.Str) != ""
	}
	for _, block := range content.Array() {
		if t := block.Get("type").Str; (t == "text" || t == "input_text") && strings.TrimSpace(block.Get("text").Str) != "" {
			return true
		}
	}
	return false
}

func (l *ledger) droid(path string) {
	s := newSession(l, "droid", stem(path))
	var last int64
	l.lines(path, func(line []byte) {
		x := gjson.ParseBytes(line)
		if x.Get("type").Str == "session_start" {
			s.id = hash("droid", pick(x.Get("id").Str, stem(path)))
			return
		}
		if x.Get("type").Str != "message" {
			return
		}
		t := millis(x.Get("timestamp").String())
		if t <= 0 || t > latest {
			return
		}
		last = max(t, last)
		switch x.Get("message.visibility").Str {
		case "user_only", "llm_only":
			return
		}
		if value(x, "message.role", "role") == "user" && userText(child(x, "message.content", "text")) {
			s.prompt(value(x, "id", "message.id", "uuid"), t)
		}
	})
	settings := strings.TrimSuffix(path, ".jsonl") + ".settings.json"
	if _, err := os.Stat(settings); err != nil || last == 0 {
		return
	}
	// Droid's sibling stores cumulative usage. Child-inclusive totals and
	// thinking tokens overlap other counters, so use only this session's total.
	l.json(settings, func(x jsonValue) {
		s.name = model(x.Get("model").Str)
		i, o, c, w := counters(x.Get("tokenUsage"))
		s.usage("session-total", last, i+c+w, o, c, w)
	})
}
