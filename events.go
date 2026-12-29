package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type event struct {
	ID, Session, Thread, Kind, Source, Model, Target string
	At, End, Input, Output, Cached, Write            int64
	Phone                                            bool
	Machine, Device                                  string
}

type ledger struct {
	rows   map[string]event
	issues map[string]int
	files  int
}

func newLedger() *ledger { return &ledger{rows: map[string]event{}, issues: map[string]int{}} }
func hash(parts ...string) string {
	sum := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	return "h" + hex.EncodeToString(sum[:16])
}

var modelSeparators = strings.NewReplacer(" (", "-", ")", "", " ", "-", "_", "-")
var slug = regexp.MustCompile("^[a-z0-9][a-z0-9._-]{0,71}$")
var publicModel = regexp.MustCompile("^(gpt|o[134]|codex|chatgpt|claude|gemini|gemma|grok|deepseek|qwen|glm|kimi|moonshot|doubao|minimax|mimo|mistral|codestral|devstral|llama|command|muse|composer|cursor|kiro|copilot|opencode|sonnet|haiku|opus|fable|nova|ernie|hunyuan|yi|seed|big-pickle|auto|swe|nemotron|ling|step|spark|horizon|trinity|arcee|granite|olmo|mercury|kat|longcat|giga|internlm|abab|phi|gptoss|gptchat|solar|aider|fx|qoder|codebuddy|zcode)([0-9._-]|$)")
var version = regexp.MustCompile("^(claude-(?:opus|sonnet|haiku|fable)|gpt|gemini)-([0-9]+)-([0-9])($|-[a-z])")
var suffix = regexp.MustCompile("(-(xhigh|extra-high|extra-low|high|medium|low|minimal|thinking|tiered|trial|20[0-9]{6}))+?$")
var alias = map[string]string{"gemini-neon": "gemini-4-neon", "gemini-pro-orchestrator-neon": "gemini-4-neon", "gemini-pro-orchestrator": "gemini-4-carbon", "gemini-pro-orchestrator-argon": "gemini-4-argon", "gemini-carbon": "gemini-4-carbon", "gemini-hydrogen": "gemini-4-hydrogen", "gemini-4-hydrogen-orchestrator": "gemini-4-hydrogen", "deepseek": "deepseek"}

func model(s string) string {
	if len(s) > 180 {
		return ""
	}
	s = strings.ToLower(strings.TrimSpace(s))
	s = s[strings.LastIndex(s, "/")+1:]
	s = strings.TrimPrefix(strings.TrimPrefix(s, "anthropic."), "openai.")
	s = modelSeparators.Replace(s)
	s = strings.TrimSuffix(s, ":free")
	s = strings.TrimPrefix(s, "copilot:")
	s = suffix.ReplaceAllString(s, "")
	s = version.ReplaceAllString(s, "$1-$2.$3$4")
	if normalized, ok := alias[s]; ok {
		return normalized
	}
	if !slug.MatchString(s) || !publicModel.MatchString(s) {
		return ""
	}
	return s
}

func millis(s string) int64 {
	if len(s) == 0 || len(s) > 50 {
		return 0
	}
	if n, err := strconv.ParseFloat(s, 64); err == nil {
		if n > 1e17 {
			n /= 1e6
		} else if n > 1e14 {
			n /= 1000
		} else if n < 1e11 {
			n *= 1000
		}
		return int64(n)
	}
	if t, err := time.Parse(time.RFC3339Nano, strings.Replace(s, " ", "T", 1)); err == nil {
		return t.UnixMilli()
	}
	if t, err := time.ParseInLocation("2006-01-02 15:04:05", s, time.Local); err == nil {
		return t.UnixMilli()
	}
	return 0
}
func num(i int64) string     { return strconv.FormatInt(i, 10) }
func (e event) hosted() bool { return e.Source == "desktop" || e.Source == "t3" }
func (e event) total() int64 { return e.Input + e.Output }

const limit = 750000

func (l *ledger) warn(reason string) { l.issues[reason]++ }

var first = time.Date(2019, 1, 1, 0, 0, 0, 0, time.UTC).UnixMilli()
var latest = time.Now().Add(24 * time.Hour).UnixMilli()

func (l *ledger) put(e event) {
	if e.At < first || e.At > latest || e.End != 0 && (e.End <= e.At || e.End > latest || e.End-e.At > 7*86400000) || e.Input < 0 || e.Output < 0 || e.Cached < 0 || e.Write < 0 || e.Input > 1e10 || e.Output > 1e10 || e.Cached > e.Input || e.Write > e.Input-e.Cached {
		l.warn("时间或用量异常")
		return
	}
	if e.Kind == "usage" && e.total() == 0 {
		return
	}
	if old, ok := l.rows[e.ID]; ok {
		if e.Source == "grok" && e.Kind == "usage" {
			if e.Thread == e.Session {
				e.Thread = old.Thread
			} else if old.Thread == old.Session {
				old.Thread = e.Thread
				l.rows[e.ID] = old
			}
		}
		// Enrich a duplicate independently of which copy has better token coverage.
		if old.Device == "" && e.Device != "" {
			old.Device, old.Machine = e.Device, e.Machine
			l.rows[e.ID] = old
		} else if e.Device == "" && old.Device != "" {
			e.Device, e.Machine = old.Device, old.Machine
		}
		if old.total() > e.total() || old.total() == e.total() && (old.Model != "" || e.Model == "") && (old.Source == "desktop" || e.Source != "desktop") {
			return
		}
	} else if len(l.rows) >= limit {
		l.warn("已达本次读取上限")
		return
	}
	if e.Machine == "" {
		e.Machine, e.Device = localMachine, machineType()
	}
	l.rows[e.ID] = e
}

func (l *ledger) merge(other *ledger) {
	for _, r := range other.rows {
		l.put(r)
	}
	for k, v := range other.issues {
		l.issues[k] += v
	}
	l.files += other.files
}
func (l *ledger) sorted() []event {
	rows := make([]event, 0, len(l.rows))
	for _, r := range l.rows {
		rows = append(rows, r)
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].At == rows[j].At {
			return rows[i].ID < rows[j].ID
		}
		return rows[i].At < rows[j].At
	})
	return rows
}

// Compare ledgers only after import. A copied database and a longer original
// transcript can arrive in either order, including on different machines.
func (l *ledger) visible() []event {
	type coverage struct {
		app, native                   int64
		prompts, turns, nativePrompts bool
		grokTurns                     bool
		grokPrompt                    int
	}
	bySession := map[string]*coverage{}
	grokUsage := map[string]string{}
	rows := l.sorted()
	type bucket struct{ day, model string }
	type amounts struct{ local, exported int64 }
	cursor := map[bucket]amounts{}
	key := func(e event) bucket { return bucket{time.UnixMilli(e.At).UTC().Format("2006-01-02"), e.Model} }
	for _, r := range rows {
		if r.Kind == "usage" && (r.Source == "cursor" || r.Source == "cursor_csv") {
			a := cursor[key(r)]
			if r.Source == "cursor" {
				a.local += r.total()
			} else {
				a.exported += r.total()
			}
			cursor[key(r)] = a
		}
		group := bySession[r.Session]
		if group == nil {
			group = &coverage{}
			bySession[r.Session] = group
		}
		if r.Source == "grok" && r.Kind == "usage" && !r.grokSummary() {
			group.grokTurns = true
			if r.Thread != r.Session && r.total() > l.rows[grokUsage[r.Thread]].total() {
				grokUsage[r.Thread] = r.ID
			}
		}
		if r.hosted() {
			group.app += r.total()
			group.prompts = group.prompts || r.Kind == "prompt" || r.Kind == "managed"
			group.turns = group.turns || r.Kind == "turn"
		} else {
			group.native += r.total()
			group.nativePrompts = group.nativePrompts || r.Kind == "prompt"
		}
	}
	out := rows[:0]
	last := map[string]int64{}
	for _, r := range rows {
		group := bySession[r.Session]
		switch r.Kind {
		case "managed":
			continue
		case "usage":
			// The account CSV has no bubble IDs. Keep the larger model/day total.
			if r.Source == "cursor" || r.Source == "cursor_csv" {
				a := cursor[key(r)]
				if (r.Source == "cursor_csv") != (a.exported >= a.local) {
					continue
				}
			}
			if r.hosted() != (group.app > group.native) {
				continue
			}
			if r.Source == "grok" {
				if group.grokTurns && r.grokSummary() {
					continue
				}
				// Grok writes prompts and model usage to separate files.
				if group.grokPrompt > 0 {
					out[group.grokPrompt-1].Model = r.Model
					group.grokPrompt = 0
				}
				if r.Thread != r.Session && r.ID != grokUsage[r.Thread] {
					continue
				}
			}
		case "turn":
			if !r.hosted() && group.turns {
				continue
			}
		case "history":
			if group.prompts || group.nativePrompts {
				continue
			}
			r.Kind = "prompt"
			fallthrough
		case "prompt":
			if !r.hosted() && group.prompts {
				continue
			}
			previous := last[r.Thread]
			last[r.Thread] = r.At
			if r.At-previous < 2000 {
				continue
			}
			if r.Source == "grok" && r.Model == "" {
				group.grokPrompt = len(out) + 1
			}
		}
		out = append(out, r)
	}
	return out
}

const csvFields = "event_id,session_hash,thread_hash,source,model,target,at_ms,end_ms,input,output,cache_read,cache_write,mobile"
const shortHeader = "agent_year_v1," + csvFields
const oldHeader = "pp_wrapped_v1," + csvFields
const previousHeader = "pp_wrapped_v2," + csvFields + ",machine_hash,machine_kind"

const header = "agent_year_v1," + csvFields + ",machine_hash,machine_kind"

var validMachine = regexp.MustCompile(`^(Mac|Mac mini|Mac Studio|Mac Pro|MacBook|MacBook Pro|MacBook Air|iMac|iMac Pro|MacBook Neo|Windows PC)$`)

var digest = regexp.MustCompile("^h[0-9a-f]{32}$")
var validSource = regexp.MustCompile("^(desktop|pp|t3|codex|claude|agy|gemini|deepseek|opencode|copilot|cursor|cursor_csv|vscode|cline|roo|kilo|pi|grok|muse|kiro|fx|continue|qwen|kimi|orca_codex|orca_claude|qoder|codebuddy|zcode|droid|openclaw|other)$")

func (l *ledger) writeCSV(dst io.Writer) error {
	if _, err := io.WriteString(dst, "\ufeff"+header+"\r\n"); err != nil {
		return err
	}
	w := csv.NewWriter(dst)
	w.UseCRLF = true
	for _, e := range l.sorted() {
		phone := "0"
		if e.Phone {
			phone = "1"
		}
		if err := w.Write([]string{e.Kind, e.ID, e.Session, e.Thread, e.Source, e.Model, e.Target, num(e.At), num(e.End), num(e.Input), num(e.Output), num(e.Cached), num(e.Write), phone, e.Machine, e.Device}); err != nil {
			return err
		}
	}
	w.Flush()
	return w.Error()
}
func (l *ledger) export(path string) error {
	return writeAtomically(path, l.writeCSV)
}

func writeAtomically(path string, write func(io.Writer) error) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".agent-year-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	err = write(tmp)
	closed := tmp.Close()
	if err != nil {
		return err
	}
	if closed != nil {
		return closed
	}
	return os.Rename(tmp.Name(), path)
}

func parseRow(s string, legacy bool) (event, error) {
	rd := csv.NewReader(strings.NewReader(s))
	rd.FieldsPerRecord = 16
	if legacy {
		rd.FieldsPerRecord = 14
	}
	f, err := rd.Read()
	bad := errors.New("invalid record")
	if err != nil || !digest.MatchString(f[1]) || !digest.MatchString(f[2]) || !digest.MatchString(f[3]) || !validSource.MatchString(f[4]) || model(f[5]) != f[5] || model(f[6]) != f[6] {
		return event{}, bad
	}
	if f[4] == "pp" {
		f[4] = "desktop"
	}
	var n [7]int64
	for i, v := range f[7:14] {
		n[i], err = strconv.ParseInt(v, 10, 64)
		if err != nil || n[i] < 0 {
			return event{}, bad
		}
	}
	e := event{ID: f[1], Session: f[2], Thread: f[3], Kind: f[0], Source: f[4], Model: f[5], Target: f[6], At: n[0], End: n[1], Input: n[2], Output: n[3], Cached: n[4], Write: n[5], Phone: n[6] == 1}
	if legacy {
		e.Machine = hash("legacy")
	} else {
		e.Machine, e.Device = f[14], strings.TrimSpace(f[15])
		if e.Machine == "" {
			e.Machine = hash("legacy")
		}
		if !digest.MatchString(e.Machine) || e.Device != "" && !validLabel(e.Device) {
			return event{}, bad
		}
	}
	switch e.Kind {
	case "usage", "prompt", "turn", "managed", "task", "settled", "history":
	default:
		return event{}, bad
	}
	if (e.Kind == "turn") != (e.End != 0) || n[6] > 1 || e.Kind != "usage" && (e.Input != 0 || e.Output != 0) || e.Kind == "managed" && !e.hosted() {
		return event{}, bad
	}
	return e, nil
}
func (l *ledger) readCSV(src io.Reader) error {
	r := bufio.NewReaderSize(src, 8192)
	h, err := r.ReadSlice('\n')
	head := strings.TrimSpace(strings.TrimPrefix(string(h), "\ufeff"))
	if err != nil {
		return fmt.Errorf("CSV 缺少表头")
	}
	switch head {
	case header, shortHeader, oldHeader, previousHeader, shortHeader + ",machine_hash", strings.TrimSuffix(previousHeader, ",machine_kind"):
	default:
		if columns := cursorHeader(head); columns != nil {
			return l.cursorCSV(r, columns)
		}
		return fmt.Errorf("不是可识别的年度回顾或 Grok Build CSV")
	}
	for count := 0; count < limit; count++ {
		line, err := r.ReadSlice('\n')
		if errors.Is(err, bufio.ErrBufferFull) {
			for errors.Is(err, bufio.ErrBufferFull) {
				_, err = r.ReadSlice('\n')
			}
			l.warn("CSV 行过长")
			if err != nil {
				return err
			}
			continue
		}
		if s := strings.TrimSpace(string(line)); s != "" {
			if strings.HasSuffix(head, ",machine_hash") {
				s += ","
			}
			e, problem := parseRow(s, head == oldHeader || head == shortHeader)
			if problem != nil {
				l.warn("CSV 无效行")
			} else {
				l.put(e)
			}
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
	}
	l.warn("CSV 行数超限")
	return nil
}
