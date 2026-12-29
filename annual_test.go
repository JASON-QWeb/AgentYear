package main

import (
	"bytes"
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/klauspost/compress/zstd"
)

func write(t *testing.T, home, path, body string) string {
	t.Helper()
	path = filepath.Join(home, path)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if strings.HasSuffix(path, ".zst") || strings.HasSuffix(path, ".zstd") {
		encoder, err := zstd.NewWriter(nil)
		if err != nil {
			t.Fatal(err)
		}
		body = string(encoder.EncodeAll([]byte(body), nil))
		encoder.Close()
	}
	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}
func totalsOf(l *ledger) (int, int64) {
	var p int
	var n int64
	for _, e := range l.visible() {
		if e.Kind == "prompt" {
			p++
		}
		n += e.total()
	}
	return p, n
}
func TestMirroredSessions(t *testing.T) {
	home := t.TempDir()
	p := write(t, home, ".pp-code/userdata/statev2.sqlite", "")
	db, err := sql.Open("sqlite3", p)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`
 CREATE TABLE orchestration_v2_projection_threads(thread_id,payload_json);
 INSERT INTO orchestration_v2_projection_threads VALUES ('private-thread','{"modelSelection":{"model":"gpt-5.5"}}');
 CREATE TABLE orchestration_v2_projection_runs(run_id,provider_thread_id,payload_json);
 INSERT INTO orchestration_v2_projection_runs VALUES ('run','pt','{"modelSelection":{"model":"gpt-5.5"}}');
 CREATE TABLE orchestration_v2_projection_provider_threads(provider_thread_id,provider,payload_json);
 INSERT INTO orchestration_v2_projection_provider_threads VALUES ('pt','codex','{"nativeThreadRef":{"nativeId":"shared-session"}}');
 CREATE TABLE orchestration_v2_projection_messages(message_id,thread_id,created_at,run_id,role,payload_json);
 INSERT INTO orchestration_v2_projection_messages VALUES ('one','private-thread','2025-12-31T15:58:01Z','run','user','{"text":"DO_NOT_EXPORT","createdBy":"user","creationSource":"mobile"}');
 INSERT INTO orchestration_v2_projection_messages VALUES ('two','private-thread','2025-12-31T15:59:01Z','run','user','{"createdBy":"user","scheduledTaskId":"bot"}');
 CREATE TABLE orchestration_v2_projection_provider_turns(provider_turn_id,thread_id,provider_thread_id,started_at,completed_at,payload_json);
 INSERT INTO orchestration_v2_projection_provider_turns VALUES ('turn','private-thread','pt','2025-12-31T15:58:05Z','2025-12-31T15:58:15Z','{"turnTokenUsage":{"inputTokens":10,"outputTokens":2}}');
 `)
	if err != nil {
		t.Fatal(err)
	}
	db.Close()
	local := newLedger()
	local.appDB(p, "desktop")
	local.appDB(p, "t3")
	transcript := `{"type":"session_meta","timestamp":"2025-12-31T15:58:01Z","payload":{"source":"vscode","id":"shared-session"}}
{"type":"event_msg","timestamp":"2025-12-31T15:58:11Z","payload":{"type":"item_completed","item":{"type":"UserMessage","id":"msg"}}}
{"type":"turn_context","payload":{"model":"openai/gpt-5.5"}}
{"type":"token_usage_record","timestamp":"2025-12-31T15:58:14Z","payload":{"response_id":"resp_1","usage":{"input_tokens":20,"output_tokens":5,"cached_input_tokens":8}}}
{"type":"event_msg","timestamp":"2025-12-31T15:58:14Z","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":20,"output_tokens":5}}}}
{"bad":`
	native := newLedger()
	for _, path := range []string{"archive.jsonl.zst", "rollout.jsonl"} {
		native.codex(write(t, home, path, transcript))
	}
	var buf bytes.Buffer
	if err := native.writeCSV(&buf); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := local.readCSV(bytes.NewReader(buf.Bytes())); err != nil {
			t.Fatal(err)
		}
	}
	if p, n := totalsOf(local); p != 1 || n != 25 {
		t.Fatalf("double counting %d %d", p, n)
	}
	buf.Reset()
	local.writeCSV(&buf)
	for _, private := range []string{"private-thread", "shared-session", "DO_NOT_EXPORT", "resp_1", home} {
		if strings.Contains(buf.String(), private) {
			t.Fatal("privacy leak")
		}
	}
	if native.issues["不完整的日志行"] != 2 {
		t.Fatal("truncated input was not reported")
	}
}

func TestEditorsAndDeepSeek(t *testing.T) {
	home := t.TempDir()
	isolateSources(t)
	write(t, home, "Library/Application Support/Code/User/workspaceStorage/p/chatSessions/cc.jsonl", `{"kind":0,"v":{"sessionId":"s","requests":[]}}
{"kind":2,"k":["requests"],"v":[{"requestId":"req1","timestamp":1735700000000,"modelId":"copilot/gpt-5.5"}]}
{"kind":1,"k":["requests",0,"result"],"v":{"metadata":{"promptTokens":100,"outputTokens":5,"resolvedModel":"deepseek-v4-flash"}}}`)
	cursor := write(t, home, "Library/Application Support/Cursor/User/globalStorage/state.vscdb", "")
	db, err := sql.Open("sqlite3", cursor)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`CREATE TABLE cursorDiskKV(key,value);
 INSERT INTO cursorDiskKV VALUES('bubbleId:abc:user','{"type":1,"createdAt":"2025-01-01T01:00:00Z"}'),
 ('bubbleId:abc:assistant','{"type":2,"createdAt":"2025-01-01T01:00:02Z","modelInfo":{"modelName":"deepseek-v4-flash"},"tokenCount":{"inputTokens":100,"outputTokens":3}}');`)
	if err != nil {
		t.Fatal(err)
	}
	db.Close()
	write(t, home, ".dsh/sessions/a/sid/session.v4.jsonl.zstd", `{"type":"session","id":"dsh"}
{"type":"user/message","time":1735700000000,"seq":1,"data":{"source":{"kind":"user"}}}
{"type":"user/message","time":1735700030000,"seq":2,"data":{"source":{"kind":"agent"}}}
{"type":"assistant/message","time":1735700035000,"seq":3,"data":{"message":{"model":"deepseek-v4-flash"},"usage":{"inputTokens":3,"outputTokens":1,"cacheReadTokens":10,"totalTokens":14}}}`)
	write(t, home, ".deepseek/conversations.json", `[{"id":"abc","mapping":{"1":{"message":{"model":"deepseek-v4-flash","inserted_at":"2025-01-01T04:30:00+08:00","fragments":[{"type":"REQUEST","content":"private"}]}}}}]`)
	l := discover(home).run(context.Background(), func(int, int) {})
	if p, n := totalsOf(l); p != 4 || n != 222 {
		t.Fatal(p, n, l.issues)
	}
	for _, e := range l.visible() {
		if e.Model != "deepseek-v4-flash" {
			t.Fatal(e.Source, e.Model)
		}
	}
	for range 2 {
		if err := l.readCSV(strings.NewReader("Date,Model,Cache Read,Output Tokens,Total Tokens\n2025-01-01T01:00:02Z,deepseek-v4-flash,80,3,103\n")); err != nil {
			t.Fatal(err)
		}
	}
	if _, n := totalsOf(l); n != 222 {
		t.Fatal("Cursor export overlaps native records", n)
	}
}
func TestCSVRecoveryAndModelNormalization(t *testing.T) {
	l := newLedger()
	s := newSession(l, "claude", "sid")
	s.name = model("anthropic/claude-opus-5-5-20261218")
	if s.name != "claude-opus-5.5" || model("Gemini 4 Neon (XHigh)") != "gemini-4-neon" {
		t.Fatal(s.name)
	}
	t0 := time.Date(2025, 1, 1, 2, 0, 0, 0, time.Local).UnixMilli()
	s.usage("same", t0, 43, 5, 20, 0)
	s.usage("same", t0, 43, 10, 20, 0)
	var b bytes.Buffer
	l.writeCSV(&b)
	lines := strings.Split(b.String(), "\r\n")
	valid := lines[1]
	incoming := lines[0] + "\n\"broken\n" + strings.Repeat("x", 20000) + "\n" + strings.Replace(valid, s.name, "=cmd", 1) + "\n" + valid + "\n" + valid
	target := newLedger()
	if err := target.readCSV(strings.NewReader(incoming)); err != nil {
		t.Fatal(err)
	}
	if p, n := totalsOf(target); p != 0 || n != 53 || len(target.issues) != 2 {
		t.Fatal(p, n, target.issues)
	}
	if err := target.readCSV(strings.NewReader("random,data\n2,2")); err == nil {
		t.Fatal("accepted non-report CSV")
	}
	target.put(event{ID: "bad", Kind: "turn", At: t0, End: t0 - 1})
	if len(target.rows) != 1 {
		t.Fatal("backwards span accepted")
	}
}

func TestMachineAttributionSurvivesRepeatedAndMergedExports(t *testing.T) {
	at := time.Date(2025, 12, 31, 21, 0, 0, 0, time.Local).UnixMilli()
	row := func(key string, n int64) event {
		return event{ID: hash(key), Session: hash(key), Thread: hash(key), Kind: "usage", Source: "codex", Model: "gpt-5.5", At: at, Input: n, Device: "Mac mini", Machine: hash(key)}
	}
	transfer := func(src, dst *ledger) string {
		t.Helper()
		var csv bytes.Buffer
		if err := src.writeCSV(&csv); err != nil {
			t.Fatal(err)
		}
		if err := dst.readCSV(bytes.NewReader(csv.Bytes())); err != nil {
			t.Fatal(err)
		}
		return csv.String()
	}
	a, b, c := newLedger(), newLedger(), newLedger()
	a.put(row("one", 13))
	b.put(row("two", 23))
	transfer(a, b)
	csv := transfer(a, b)
	transfer(b, c)
	transfer(a, c)
	transfer(c, b)
	yr := summarize(b, c, "").Years[2025]
	if len(yr.Machines) != 2 || yr.Machines[hash("one")].Tokens != 13 || yr.Machines[hash("two")].Tokens != 23 || yr.Models["gpt-5.5"].Input != 36 {
		t.Fatal("machine attribution lost after re-export", yr)
	}
	bad := newLedger()
	if err := bad.readCSV(strings.NewReader(strings.Replace(csv, "Mac mini", "=formula", 1))); err != nil || len(bad.rows) != 0 {
		t.Fatal("untrusted device label accepted")
	}
	old := newLedger()
	legacy := strings.Replace(strings.Replace(csv, header, oldHeader, 1), ","+hash("one")+",Mac mini", "", 1)
	if err := old.readCSV(strings.NewReader(legacy)); err != nil || len(old.rows) != 1 || len(summarize(old, newLedger(), "").Years[2025].Machines) != 0 {
		t.Fatal("legacy CSV should have usage but no invented machine")
	}
}

func TestImportPreviousExport(t *testing.T) {
	l := newLedger()
	original := event{ID: hash("message"), Session: hash("session"), Thread: hash("thread"), Kind: "prompt", Source: "desktop", At: 1735700000000, Machine: hash("mac"), Device: "Mac mini"}
	l.put(original)
	var buf bytes.Buffer
	if err := l.writeCSV(&buf); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(buf.String(), "pp_wrapped") || strings.Contains(buf.String(), ",pp,") {
		t.Fatal("legacy export identifiers")
	}
	old := strings.Replace(strings.Replace(buf.String(), header, previousHeader, 1), ",desktop,", ",pp,", 1)
	imported := newLedger()
	if err := imported.readCSV(strings.NewReader(old)); err != nil {
		t.Fatal(err)
	}
	if imported.rows[original.ID] != original {
		t.Fatal("failed to migrate attribution")
	}
	imported.merge(l)
	if n, _ := totalsOf(imported); n != 1 {
		t.Fatal("duplicate import")
	}
}
