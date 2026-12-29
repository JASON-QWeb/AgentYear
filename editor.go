package main

import (
	"github.com/tidwall/gjson"
	"os"
	"path/filepath"
	"strings"
)

func (l *ledger) json(path string, fn func(jsonValue)) {
	f, err := os.Stat(path)
	if err != nil || f.Size() > 96<<20 {
		l.warn("文件过大或无法访问")
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		l.warn("文件无法读取")
		return
	}
	data = []byte(strings.TrimPrefix(string(data), "\ufeff"))
	if !gjson.ValidBytes(data) {
		l.warn("对话文件不完整")
		return
	}
	fn(gjson.ParseBytes(data))
}
func (l *ledger) editor(path, source string) {
	if source == "cline" || source == "roo" || source == "kilo" {
		s := newSession(l, source, filepath.Base(filepath.Dir(path)))
		l.json(path, func(x jsonValue) {
			x.ForEach(func(_, v jsonValue) bool {
				t := v.Get("ts").Int()
				switch v.Get("say").Str {
				case "task", "user_feedback":
					s.name = ""
					s.prompt("", t)
				case "api_req_started":
					u := v.Get("text")
					if u.Type == gjson.String {
						u = gjson.Parse(u.Str)
					}
					s.name = model(value(u, "model", "modelId", "apiModelId", "modelInfo.modelId"))
					i, o, c, w := counters(u)
					s.usage("", t, i+c+w, o, c, w)
				}
				return true
			})
		})
		s.inferModels()
		return
	}
	// VS Code stores a snapshot followed by append/replace operations on requests.
	s := newSession(l, source, stem(path))
	requests := map[int]jsonValue{}
	collect := func(x jsonValue) {
		if id := x.Get("sessionId").Str; id != "" {
			s.id = hash(source, id)
		}
		if x.Get("requests").IsArray() {
			clear(requests)
			for i, v := range x.Get("requests").Array() {
				requests[i] = v
			}
		}
	}
	if strings.HasSuffix(path, ".jsonl") {
		l.lines(path, func(b []byte) {
			if !gjson.ValidBytes(b) {
				l.warn("编辑器历史行不完整")
				return
			}
			x := gjson.ParseBytes(b)
			v := x.Get("v")
			k := x.Get("k").Array()
			if len(k) == 0 && x.Get("kind").Int() == 0 {
				collect(v)
				return
			}
			if len(k) == 0 && x.Get("kind").Int() == 2 {
				for _, item := range v.Array() {
					requests[len(requests)] = item
				}
				return
			}
			if len(k) == 0 {
				return
			}
			if k[0].Str != "requests" {
				return
			}
			if len(k) == 1 {
				start := int(x.Get("i").Int())
				if !x.Get("i").Exists() && x.Get("kind").Int() == 2 {
					start = len(requests)
				}
				if start < 0 || start > 100000 {
					return
				}
				for i := range requests {
					if i >= start {
						delete(requests, i)
					}
				}
				for i, r := range v.Array() {
					requests[start+i] = r
				}
			} else {
				index := int(k[1].Int())
				if len(k) == 2 {
					requests[index] = v
					return
				}
				req := requests[index]
				switch k[2].Str {
				case "result", "usage", "modelId":
					if req.IsObject() {
						key := k[2].Str
						combined := "{\"" + key + "\":" + v.Raw + "," + strings.TrimPrefix(req.Raw, "{")
						requests[index] = gjson.Parse(combined)
					}
				}
			}
		})
	} else {
		l.json(path, collect)
	}
	for _, x := range requests {
		t := millis(value(x, "timestamp", "createdAt", "time"))
		if t == 0 {
			l.warn("编辑器消息缺少时间")
			continue
		}
		key := value(x, "requestId", "id")
		s.name = model(value(x, "result.metadata.resolvedModel", "result.metadata.modelId", "modelId", "model", "result.metadata.model", "modelSelector.id"))
		s.prompt(key, t)
		u := child(x, "usage", "result.usage", "result.metadata.usage", "result.metadata.tokenUsage", "tokenUsage", "result.metadata")
		i, o, c, w := counters(u)
		s.usage(key, t, i, o, c, w)
		if duration := x.Get("result.timings.totalElapsed").Int(); duration > 0 {
			s.span(key, t, t+duration)
		}
	}
}

func (l *ledger) conversation(path, source string) {
	l.json(path, func(x jsonValue) {
		if source == "opencode" {
			l.openMessage(x, x.Get("id").Str, x.Get("sessionID").Str, x.Get("time.created").Int(), source)
			return
		}
		each := func(index, conv jsonValue) bool {
			id := pick(value(conv, "id", "sessionId", "chat_session_id", "session_id"), stem(path)+"-"+index.String())
			s := newSession(l, source, id)
			msgs := child(conv, "mapping", "messages", "history", "chat", "data.messages", "data.biz_data.chat_messages")
			if !msgs.Exists() && conv.IsArray() {
				msgs = conv
			}
			msgs.ForEach(func(k, row jsonValue) bool {
				m := row
				if row.Get("message").IsObject() {
					m = row.Get("message")
				}
				t := millis(pick(value(m, "timestamp", "inserted_at", "created_at", "create_time", "createdAt", "time"), value(row, "timestamp", "createdAt")))
				key := pick(value(m, "id", "message_id", "uuid"), value(row, "id"), k.String())
				if source == "deepseek" {
					role := strings.ToUpper(value(m, "role", "fragments.0.type", "author.role"))
					if role == "USER" || role == "REQUEST" || role == "HUMAN" || m.Get("fragments.#(type==\"REQUEST\")").Exists() {
						s.name = pick(model(m.Get("model").Str), model(conv.Get("model").Str))
						s.prompt(key, t)
						return true
					}
				}
				s.message(m, key, t)
				return true
			})
			s.inferModels()
			if source == "deepseek" {
				for _, key := range s.promptIDs {
					if e, ok := l.rows[key]; ok && e.Model == "" {
						e.Model = "deepseek"
						l.rows[key] = e
					}
				}
			}
			return true
		}
		if x.IsArray() && (x.Get("0.mapping").Exists() || x.Get("0.messages").Exists()) {
			x.ForEach(each)
		} else {
			each(jsonValue{}, x)
		}
	})
}
