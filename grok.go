package main

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/tidwall/gjson"
)

func (l *ledger) grokUsage(path string) {
	dir := filepath.Dir(path)
	host := filepath.Dir(filepath.Dir(dir))
	sid := filepath.Base(dir)
	// Child usage is already included in the parent's turns.
	if _, err := os.Stat(filepath.Join(host, "grok-task-depths", sid)); err == nil {
		return
	}
	l.json(path, func(x jsonValue) {
		s := newSession(l, "grok", pick(x.Get("sessionId").Str, sid))
		turns := x.Get("turns")
		if !turns.IsArray() || turns.Get("#").Int() == 0 {
			u := x.Get("session")
			if at := millis(pick(value(u, "endedAt", "updatedAt"), value(x, "endedAt", "updatedAt"))); at > 0 && !u.Get("usageIsIncomplete").Bool() {
				s.grokTurn(u, "", "session-total", at)
			}
			return
		}
		turns.ForEach(func(index, turn jsonValue) bool {
			if turn.Get("usageIsIncomplete").Bool() {
				return true
			}
			at := millis(value(turn, "endedAt", "timestamp", "startedAt"))
			id := turn.Get("turnId").Str
			key := pick(id, turn.Get("turnNumber").String(), index.String())
			s.grokTurn(turn, id, "turn-"+key, at)
			return len(l.rows) < limit
		})
	})
}

func (s *session) grokTurn(u jsonValue, turn, fallback string, at int64) {
	// Cache and reasoning are subsets of the reported input and output.
	add := func(name, key string, usage jsonValue) bool {
		i, o, c, w := counters(usage)
		if i == 0 && o == 0 {
			return false
		}
		e := s.base("usage", key, at)
		e.Model = model(name)
		switch {
		case turn != "":
			// Keep each session's model hint until shared turns are deduplicated.
			e.Thread = hash("grok", "usage", turn, pick(e.Model, name))
		case fallback == "session-total":
			e.ID = hash("grok-total", s.id, e.Model)
		}
		e.Input, e.Output, e.Cached, e.Write = i, o, c, w
		s.log.put(e)
		return true
	}
	used := false
	u.Get("modelUsage").ForEach(func(k, v jsonValue) bool {
		key := k.Str + num(at)
		if strings.HasPrefix(fallback, "turn-") {
			key = fallback + ":" + k.Str
		}
		if add(k.Str, key, v) {
			used = true
		}
		return true
	})
	if !used {
		add(pick(value(u, "primaryModelId", "modelId", "model"), "grok"), fallback, u)
	}
}

func (e event) grokSummary() bool {
	return e.Thread == e.Session && e.ID == hash("grok-total", e.Session, e.Model)
}

func (l *ledger) grokHistory(path string) {
	l.lines(path, func(line []byte) {
		x := gjson.ParseBytes(line)
		sid := value(x, "session_id", "sessionId")
		prompt := strings.TrimSpace(x.Get("prompt").Str)
		if sid == "" || x.Get("is_bash").Bool() || prompt == "" || strings.HasPrefix(prompt, "/") {
			return
		}
		s := newSession(l, "grok", sid)
		s.prompt(value(x, "prompt_id", "turnId"), millis(x.Get("timestamp").String()))
	})
}

func (l *ledger) grokTranscript(path string) {
	s := newSession(l, "grok", stem(path))
	l.lines(path, func(line []byte) {
		x := gjson.ParseBytes(line)
		if value(x, "role", "message.role") != "user" || x.Get("isMeta").Bool() || x.Get("synthetic").Bool() {
			return
		}
		content := child(x, "message.content", "content")
		body := content.Str
		if content.IsArray() {
			var b strings.Builder
			content.ForEach(func(_, block jsonValue) bool {
				if block.Get("type").Str == "text" {
					b.WriteString(block.Get("text").Str)
				}
				return true
			})
			body = b.String()
		}
		at := millis(value(x, "timestamp", "createdAt", "message.timestamp"))
		body = strings.TrimSpace(body)
		if after, ok := strings.CutPrefix(body, "<timestamp>"); ok {
			stamp, text, _ := strings.Cut(after, "</timestamp>")
			if at == 0 {
				at = grokTimestamp(strings.TrimSpace(stamp))
			}
			body = strings.TrimSpace(text)
		}
		if _, query, ok := strings.Cut(body, "<user_query>"); ok {
			body, _, _ = strings.Cut(query, "</user_query>")
		} else if strings.HasPrefix(body, "<") {
			return
		}
		body = strings.TrimSpace(body)
		if at > 0 && body != "" && !strings.HasPrefix(body, "/") {
			// Prefer prompt_history.jsonl when both sources describe the session.
			l.put(s.base("history", value(x, "turnId", "id", "uuid"), at))
		}
	})
}

func grokTimestamp(stamp string) int64 {
	if t := millis(stamp); t > 0 {
		return t
	}
	date, zone, ok := strings.Cut(strings.Join(strings.Fields(stamp), " "), " (")
	if !ok {
		return 0
	}
	zone = strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(zone, "UTC"), "GMT"), ")")
	zone = strings.ReplaceAll(zone, "−", "-")
	if zone == "" {
		zone = "+00:00"
	} else {
		if !strings.Contains(zone, ":") {
			zone += ":00"
		}
		if strings.IndexByte(zone, ':') == 2 {
			zone = zone[:1] + "0" + zone[1:]
		}
	}
	for _, format := range []string{"1/2/2006, 3:04 PM", "1/2/2006, 15:04", "Jan 2, 2006, 3:04 PM", "2006-01-02 15:04"} {
		if t, err := time.Parse(format+" -07:00", date+" "+zone); err == nil {
			return t.UnixMilli()
		}
	}
	return 0
}
