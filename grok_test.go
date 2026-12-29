package main

import (
	"bytes"
	"context"
	"math"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tidwall/gjson"
)

func TestGrokBuildUsage(t *testing.T) {
	isolateSources(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	write(t, home, ".t3/userdata/usage-model-rates.json", `{"document":{"xai/grok-4.6":{"input_cost_per_token":0.001,"output_cost_per_token":0.002,"cache_read_input_token_cost":0.0001}}}`)
	root := ".grok/agent-host/"
	turn := `{"turnNumber":1,"turnId":"private-turn","endedAt":"2025-01-02T09:16:31.013236+00:00","primaryModelId":"grok-4.6","inputTokens":16694,"outputTokens":52,"cachedReadTokens":6528,"reasoningTokens":44,"totalTokens":16746,"modelUsage":{"grok-4.6":{"inputTokens":16694,"outputTokens":52,"cachedReadTokens":6528,"reasoningTokens":44}}}`
	write(t, home, root+"sessions/private-id/usage.json", `{"sessionId":"private-id","session":{"inputTokens":99999,"outputTokens":111},"turns":[`+turn+`,
	{"turnId":"multi","endedAt":"2025-01-02T09:19:00Z","inputTokens":72,"outputTokens":8,"modelUsage":{"gpt-5":{"inputTokens":40,"outputTokens":5,"cacheCreationTokens":10},"grok-4.6":{"inputTokens":32,"outputTokens":3}}},
	{"turnId":"usage:child:1","endedAt":"2025-01-02T09:19:03Z","primaryModelId":"grok-4.6","inputTokens":2,"outputTokens":3},
	{"turnId":"pending","usageIsIncomplete":true,"inputTokens":456}]}`)
	write(t, home, root+"sessions/fork/usage.json", `{"sessionId":"fork","turns":[`+turn+`,{"endedAt":"2024-12-20T14:00:00Z","primaryModelId":"grok-4.6","inputTokens":10,"outputTokens":1}]}`)
	write(t, home, root+"grok-task-depths/child", "1")
	write(t, home, root+"sessions/child/usage.json", `{"turns":[{"turnId":"separate-child","endedAt":"2025-01-02T09:19:03Z","inputTokens":2,"outputTokens":3}]}`)
	write(t, home, root+"sessions/private-id/meta.json", `{"title":"DO_NOT_EXPORT"}`)
	write(t, home, root+"projects/p/agent-transcripts/private-id/subagents/child/child.jsonl", `{"role":"user","timestamp":1735799000000,"content":"tool"}`)
	write(t, home, ".grok/sessions/demo/private-id/updates.jsonl", `{"params":{"sessionId":"private-id","_meta":{"agentTimestampMs":1735809391000},"update":{"prompt_id":"private-turn","sessionUpdate":"turn_completed","usage":{"modelUsage":{"grok-4.6":{"inputTokens":1,"outputTokens":1}}}}}}`)
	write(t, home, ".grok/sessions/demo/prompt_history.jsonl", `{"session_id":"private-id","timestamp":"2025-01-02T09:16:25.730077Z","prompt":"DO_NOT_EXPORT","is_bash":false}
{"session_id":"private-id","timestamp":"2025-01-02T09:17:00Z","prompt":"ls","is_bash":true}
{"session_id":"private-id","timestamp":"2025-01-02T09:17:11Z","prompt":"/help"}`)
	write(t, home, root+"projects/p/agent-transcripts/private-id/private-id.jsonl", `{"role":"user","message":{"content":[{"type":"text","text":"<timestamp>2025-01-02T09:16:00Z</timestamp><user_query>DO_NOT_EXPORT</user_query>"}]}}`)
	l := discover(home).run(context.Background(), func(int, int) {})
	if p, n := totalsOf(l); p != 1 || n != 16746+80+5+11 || len(l.issues) > 0 {
		t.Fatal(p, n, l.issues, l.files)
	}
	var cache, writeTokens int64
	for _, e := range l.visible() {
		cache += e.Cached
		writeTokens += e.Write
		if e.Source != "grok" || e.Kind == "prompt" && (e.At != millis("2025-01-02T09:16:25.730077Z") || e.Model != "grok-4.6") {
			t.Fatal(e)
		}
	}
	if cache != 6528 || writeTokens != 10 {
		t.Fatal(cache, writeTokens)
	}
	y := summarize(l, newLedger(), "").Years
	if y[2024].Models["grok-4.6"].Input != 10 || y[2025].Models["gpt-5"].Output != 5 || y[2025].Models["grok-4.6"].Input != 16728 {
		t.Fatal(y)
	}
	want := (16728-6528)*0.001 + 6528*0.0001 + 58*0.002
	if cost := y[2025].Spend["grok-4.6"]; math.Abs(cost-want) > 1e-9 {
		t.Fatal(cost)
	}
	var out bytes.Buffer
	if err := l.writeCSV(&out); err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"DO_NOT_EXPORT", "private-id", "private-turn", home} {
		if strings.Contains(out.String(), secret) {
			t.Fatal("leaked session data")
		}
	}
	merged := newLedger()
	if err := merged.readCSV(&out); err != nil {
		t.Fatal(err)
	}
	merged.merge(l)
	if p, n := totalsOf(merged); p != 1 || n != 16842 {
		t.Fatal(p, n)
	}
}

func TestGrokSharedTurn(t *testing.T) {
	at := millis("2025-02-09T09:00:00Z")
	var copies []*ledger
	for _, id := range []string{"original", "fork"} {
		l := newLedger()
		s := newSession(l, "grok", id)
		if id == "original" {
			s.prompt("query", at-5000)
			s.grokTurn(gjson.Parse(`{"inputTokens":6,"primaryModelId":"gpt-5"}`), "next", "turn-next", at+60000)
		}
		s.grokTurn(gjson.Parse(`{"inputTokens":10,"primaryModelId":"grok-4.6"}`), "same", "turn-same", at)
		copies = append(copies, l)
	}
	for _, first := range []int{0, 1} {
		l := newLedger()
		l.merge(copies[first])
		l.merge(copies[1-first])
		if p, n := totalsOf(l); p != 1 || n != 16 || l.visible()[0].Model != "grok-4.6" {
			t.Fatal(l.visible())
		}
	}
}

func TestGrokTimestamp(t *testing.T) {
	for _, stamp := range []string{"2/9/2025, 3:04 PM (UTC+5:30)", "2/9/2025, 1:34 AM (GMT−8)", "2/9/2025, 9:34 AM (UTC)"} {
		if grokTimestamp(stamp) != millis("2025-02-09T09:34:00Z") {
			t.Fatal(stamp)
		}
	}
}

func TestGrokBuildCustomHomeAndFolder(t *testing.T) {
	isolateSources(t)
	home, custom := t.TempDir(), t.TempDir()
	t.Setenv("GROK_HOME", custom)
	write(t, custom, "agent-host/sessions/sid/usage.json", `{"turns":[{"turnId":"test","endedAt":"2025-02-09T09:35:00Z","primaryModelId":"grok-4.6","inputTokens":9,"outputTokens":1}]}`)
	write(t, custom, "agent-host/projects/project/agent-transcripts/sid/sid.jsonl", `{"role":"user","message":{"content":[{"type":"text","text":"<timestamp>2/9/2025, 5:34 PM (UTC+8)</timestamp>"},{"type":"text","text":"<user_query>hello</user_query>"}]}}
{"role":"assistant","timestamp":"2025-02-09T09:35:00Z","usage":{"inputTokens":100}}
{"role":"user","timestamp":"2025-02-09T09:37:00Z","message":{"content":[{"type":"tool_result","text":"ignored"}]}}`)
	write(t, custom, "agent-host/sessions/sid/session.sqlite", "not json")
	write(t, custom, "agent-host/sessions/sid/other.json", "not json")
	write(t, custom, "agent-host/projects/project/agent-transcripts/sid/extra.jsonl", "not json")
	write(t, custom, "agent-host/sessions/bad/usage.json", "{")
	manual := &scan{seen: map[string]bool{}, issues: newLedger()}
	manual.walk(filepath.Join(custom, "agent-host"), "")
	all := newLedger()
	for _, scan := range []*scan{discover(home), manual} {
		l := scan.run(context.Background(), func(int, int) {})
		if p, n := totalsOf(l); p != 1 || n != 10 || l.files != 3 || l.issues["对话文件不完整"] != 1 {
			t.Fatal(p, n, l.files, l.issues)
		}
		for _, e := range l.visible() {
			if e.Kind == "prompt" && (e.At != millis("2025-02-09T09:34:00Z") || e.Model != "grok-4.6") {
				t.Fatal(e)
			}
		}
		all.merge(l)
	}
	if p, n := totalsOf(all); p != 1 || n != 10 {
		t.Fatal(p, n)
	}
}

func TestGrokLegacyAndInvalidTurns(t *testing.T) {
	isolateSources(t)
	home := t.TempDir()
	write(t, home, ".grok/sessions/p/old/updates.jsonl", `{"params":{"sessionId":"old","_meta":{"agentTimestampMs":1735700000000},"update":{"sessionUpdate":"turn_completed","usage":{"inputTokens":8,"outputTokens":2}}}}`)
	write(t, home, ".grok/agent-host/sessions/new/usage.json", `{"session":{"inputTokens":12345},"turns":[
	{"turnId":"negative","inputTokens":-10,"outputTokens":5,"endedAt":"2025-02-09T09:00:00Z"},
	{"turnId":"missing","inputTokens":300},
	{"turnId":"ok","primaryModelId":"grok-4.6","modelUsage":{},"inputTokens":11,"outputTokens":2,"endedAt":"2025-02-09T09:00:00Z"}]}`)
	l := discover(home).run(context.Background(), func(int, int) {})
	if p, n := totalsOf(l); p != 0 || n != 23 || l.issues["时间或用量异常"] != 2 {
		t.Fatal(p, n, l.issues)
	}
}

func TestGrokSessionSummaryIsOnlyAFallback(t *testing.T) {
	isolateSources(t)
	home := t.TempDir()
	path := ".grok/agent-host/sessions/new/usage.json"
	write(t, home, path, `{"session":{"updatedAt":"2025-02-09T09:00:00Z","inputTokens":9,"outputTokens":1,"primaryModelId":"grok-4.6"}}`)
	fallback := discover(home).run(context.Background(), func(int, int) {})
	if _, n := totalsOf(fallback); n != 10 {
		t.Fatal(n)
	}
	write(t, home, path, `{"turns":[{"turnId":"one","endedAt":"2025-02-09T09:00:00Z","inputTokens":9,"outputTokens":1,"primaryModelId":"grok-4.6"},{"turnId":"two","endedAt":"2025-02-09T09:10:00Z","inputTokens":5,"outputTokens":4,"primaryModelId":"gpt-5"}]}`)
	details := discover(home).run(context.Background(), func(int, int) {})
	for _, order := range [][]*ledger{{fallback, details}, {details, fallback}} {
		all := newLedger()
		for _, l := range order {
			all.merge(l)
		}
		if _, n := totalsOf(all); n != 19 {
			t.Fatal(n)
		}
	}
}
