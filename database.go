package main

import (
	"context"
	"database/sql"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/tidwall/gjson"
)

type database struct {
	*sql.DB
	ctx context.Context
	log *ledger
}

func (l *ledger) database(path string, fn func(database)) {
	uriPath := filepath.ToSlash(path)
	if filepath.VolumeName(path) != "" && !strings.HasPrefix(uriPath, "/") {
		uriPath = "/" + uriPath
	}
	u := url.URL{Scheme: "file", Path: uriPath, RawQuery: "mode=ro&_busy_timeout=180"}
	// Immutable is safe only for a closed WAL database with no uncheckpointed pages.
	if _, err := os.Stat(path + "-wal"); os.IsNotExist(err) {
		u.RawQuery += "&immutable=1"
	}
	db, err := sql.Open("sqlite3", u.String())
	if err != nil {
		l.warn("数据库无法打开")
		return
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	ctx, stop := context.WithTimeout(context.Background(), 35*time.Second)
	defer stop()
	if _, err = db.ExecContext(ctx, "PRAGMA query_only=ON; PRAGMA trusted_schema=OFF"); err != nil {
		l.warn("数据库无法读取")
		return
	}
	fn(database{db, ctx, l})
}
func (db database) query(q string, handle func(*sql.Rows)) {
	rows, err := db.QueryContext(db.ctx, q)
	if err != nil {
		db.log.warn("部分数据表不可读")
		return
	}
	defer rows.Close()
	for rows.Next() {
		handle(rows)
	}
	if rows.Err() != nil {
		db.log.warn("数据库读取中断")
	}
}
func (db database) has(table string) bool {
	var n int
	return db.QueryRowContext(db.ctx, "SELECT 1 FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&n) == nil
}
func pick(values ...string) string {
	for _, s := range values {
		if s != "" {
			return s
		}
	}
	return ""
}
func driver(s string) string {
	switch s {
	case "claudeAgent", "claude-code", "claude":
		return "claude"
	case "antigravity", "agy":
		return "agy"
	case "githubCopilot":
		return "copilot"
	case "dsh":
		return "deepseek"
	}
	return s
}
func (l *ledger) appDB(path, source string) {
	l.database(path, func(db database) {
		if !db.has("orchestration_v2_projection_messages") {
			l.warn("旧版会话库")
			return
		}
		type ref struct{ session, model string }
		refs := map[string]string{}
		runs := map[string]ref{}
		attempts := map[string]string{}
		if db.has("orchestration_v2_projection_provider_threads") {
			db.query(`SELECT provider_thread_id,provider,coalesce(json_extract(payload_json,'$.nativeThreadRef.nativeId'),json_extract(payload_json,'$.nativeConversationHeadRef.nativeId'),''),coalesce(json_extract(payload_json,'$.driver'),'') FROM orchestration_v2_projection_provider_threads WHERE json_valid(payload_json)`, func(r *sql.Rows) {
				var id, p, n, d string
				if r.Scan(&id, &p, &n, &d) == nil && n != "" {
					refs[id] = hash(driver(pick(d, p)), n)
				}
			})
		}
		if db.has("orchestration_v2_projection_run_attempts") {
			db.query(`SELECT provider_thread_id,run_id,provider,coalesce(json_extract(payload_json,'$.nativeThreadId'),''),coalesce(provider_turn_id,'') FROM orchestration_v2_projection_run_attempts WHERE json_valid(payload_json) ORDER BY attempt_ordinal`, func(r *sql.Rows) {
				var pt, run, p, n, turn string
				if r.Scan(&pt, &run, &p, &n, &turn) != nil || n == "" {
					return
				}
				id := hash(driver(p), n)
				if refs[pt] != "" && !validSource.MatchString(driver(p)) {
					id = refs[pt]
				}
				attempts[run] = id
				if turn != "" {
					attempts[turn] = id
				}
			})
		}
		if db.has("orchestration_v2_projection_runs") {
			db.query(`SELECT run_id,coalesce(provider_thread_id,''),coalesce(json_extract(payload_json,'$.modelSelection.model'),'') FROM orchestration_v2_projection_runs WHERE json_valid(payload_json)`, func(r *sql.Rows) {
				var run, pt, m string
				if r.Scan(&run, &pt, &m) == nil {
					runs[run] = ref{pick(attempts[run], refs[pt]), model(m)}
				}
			})
		}
		threads := map[string]string{}
		db.query(`SELECT thread_id,coalesce(json_extract(payload_json,'$.modelSelection.model'),''),coalesce(json_extract(payload_json,'$.settledAt'),'') FROM orchestration_v2_projection_threads WHERE json_valid(payload_json)`, func(r *sql.Rows) {
			var thread, m, at string
			if r.Scan(&thread, &m, &at) != nil {
				return
			}
			threads[thread] = model(m)
			if at != "" {
				t := hash("app", thread)
				l.put(event{ID: hash("settled", t), Thread: t, Session: t, Kind: "settled", Source: source, At: millis(at)})
			}
		})
		db.query(`SELECT message_id,thread_id,created_at,coalesce(run_id,''),coalesce(json_extract(payload_json,'$.creationSource'),''), coalesce(json_extract(payload_json,'$.createdBy'),'user'),json_extract(payload_json,'$.scheduledTaskId') IS NOT NULL,coalesce(substr(ltrim(json_extract(payload_json,'$.text')),1,1),'') FROM orchestration_v2_projection_messages WHERE role='user' AND json_valid(payload_json)`, func(r *sql.Rows) {
			var id, thread, dt, run, origin, by, initial string
			var scheduled int
			if r.Scan(&id, &thread, &dt, &run, &origin, &by, &scheduled, &initial) != nil {
				l.warn("会话记录异常")
				return
			}
			if run == "" && (strings.HasPrefix(thread, "import:") || strings.HasPrefix(thread, "thread:import:")) {
				return
			}
			t := hash("app", thread)
			ref := runs[run]
			kind := "prompt"
			if by != "user" || scheduled != 0 || initial == "/" || strings.HasPrefix(id, "async-answer:") || origin == "server" && run != "" {
				kind = "managed"
			}
			l.put(event{ID: hash("message", thread, id), Thread: t, Session: pick(ref.session, t), Kind: kind, Source: source, Model: pick(ref.model, threads[thread]), At: millis(dt), Phone: origin == "mobile"})
		})
		if db.has("orchestration_v2_projection_provider_turns") {
			db.query(`SELECT provider_turn_id,thread_id,provider_thread_id,coalesce(started_at,''),completed_at,coalesce(json_extract(payload_json,'$.model'),''),coalesce(json_extract(payload_json,'$.turnTokenUsage'),'') FROM orchestration_v2_projection_provider_turns WHERE completed_at IS NOT NULL AND json_valid(payload_json)`, func(r *sql.Rows) {
				var id, thread, pt, start, end, m, data string
				if r.Scan(&id, &thread, &pt, &start, &end, &m, &data) != nil {
					return
				}
				t := hash("app", thread)
				a, b := millis(start), millis(end)
				e := event{ID: hash("turn", id), Kind: "turn", Thread: t, Session: pick(attempts[id], refs[pt], t), Source: source, At: a, End: b}
				if a > 0 && b > a {
					l.put(e)
				}
				u := gjson.Parse(data)
				if !u.Get("localCommand").Bool() {
					e.Kind = "usage"
					e.ID = hash("usage", id)
					e.At = b
					e.End = 0
					e.Model = pick(model(u.Get("models.0").String()), model(m), threads[thread])
					e.Input, e.Output, e.Cached, e.Write = counters(u)
					if e.total() > 0 {
						l.put(e)
					}
				}
			})
		}
		if db.has("orchestration_v2_projection_subagents") {
			db.query(`SELECT subagent_id,thread_id,coalesce(run_id,''),completed_at,coalesce(json_extract(payload_json,'$.model'),'') FROM orchestration_v2_projection_subagents WHERE origin='app_owned' AND completed_at IS NOT NULL AND json_valid(payload_json)`, func(r *sql.Rows) {
				var id, thread, run, end, m string
				if r.Scan(&id, &thread, &run, &end, &m) == nil {
					t := hash("app", thread)
					l.put(event{ID: hash("task", id), Kind: "task", Thread: t, Session: t, Source: source, Model: runs[run].model, Target: model(m), At: millis(end)})
				}
			})
		}
	})
}

func (l *ledger) openCode(path, source string) {
	l.database(path, func(db database) {
		if !db.has("message") {
			l.warn("会话数据表无法读取")
			return
		}
		db.query("SELECT id,session_id,time_created,data FROM message WHERE length(data)<8388608 ORDER BY session_id,time_created", func(r *sql.Rows) {
			var id, sid, data string
			var at int64
			if r.Scan(&id, &sid, &at, &data) == nil {
				l.openMessage(gjson.Parse(data), id, sid, at, source)
			}
		})
	})
}
func (l *ledger) openMessage(x gjson.Result, id, sid string, at int64, source string) {
	if source == "zcode" && x.Get("semantics.transcriptVisibility").Str == "hidden" {
		return
	}
	s := newSession(l, source, sid)
	s.name = model(value(x, "modelID", "model.modelID"))
	if x.Get("role").Str == "user" && !x.Get("synthetic").Bool() {
		s.prompt(id, at)
		return
	}
	if x.Get("role").Str != "assistant" {
		return
	}
	u := x.Get("tokens")
	i, o, c, w := counters(u)
	s.usage(id, at, i+c+w, o+u.Get("reasoning").Int(), c, w)
	s.span(id, at, x.Get("time.completed").Int())
}

func (l *ledger) cursor(path string) {
	l.database(path, func(db database) {
		if !db.has("cursorDiskKV") {
			return
		}
		sessions := map[string]*session{}
		db.query(`SELECT key,value FROM cursorDiskKV WHERE key LIKE 'bubbleId:%' AND length(value)<=16777216`, func(r *sql.Rows) {
			var key, raw string
			if r.Scan(&key, &raw) != nil {
				return
			}
			parts := strings.SplitN(key, ":", 3)
			if len(parts) != 3 {
				return
			}
			s := sessions[parts[1]]
			if s == nil {
				s = newSession(l, "cursor", parts[1])
				sessions[parts[1]] = s
			}
			x := gjson.Parse(raw)
			t := millis(value(x, "createdAt", "timestamp", "timingInfo.clientStartTime", "timingInfo.clientRpcSendTime"))
			if t == 0 {
				l.warn("Grok Build 消息缺少时间")
				return
			}
			s.name = model(value(x, "modelInfo.modelName", "model", "modelName"))
			switch x.Get("type").Int() {
			case 1:
				s.prompt(parts[2], t)
			case 2:
				i, o, c, w := counters(child(x, "tokenCount", "usage", "tokenUsage"))
				s.usage(parts[2], t, i, o, c, w)
				s.span(parts[2], t, millis(value(x, "timingInfo.clientEndTime", "completedAt")))
			}
		})
		for _, s := range sessions {
			s.inferModels()
		}
	})
}
