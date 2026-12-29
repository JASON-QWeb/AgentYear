package main

import (
	"github.com/tidwall/gjson"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type price struct{ input, output, read, write float64 }

func prices(home string) map[string]price {
	rates := map[string]price{}
	for _, dir := range []string{".t3", ".pp-code"} {
		path := filepath.Join(home, dir, "userdata", "usage-model-rates.json")
		if f, err := os.Stat(path); err != nil || f.Size() > 32<<20 {
			continue
		}
		b, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		gjson.GetBytes(b, "document").ForEach(func(k, v jsonValue) bool {
			key := k.Str
			if strings.Contains(key, "/") && !strings.HasPrefix(key, "gemini/") && !strings.HasPrefix(key, "deepseek/") && !strings.HasPrefix(key, "anthropic/") && !strings.HasPrefix(key, "openai/") {
				return true
			}
			name := model(key)
			if name == "" {
				return true
			}
			in, out := v.Get("input_cost_per_token"), v.Get("output_cost_per_token")
			if in.Float() <= 0 || out.Float() <= 0 || in.Float() > 1 || out.Float() > 1 {
				return true
			}
			r := price{in.Float(), out.Float(), in.Float(), in.Float()}
			if a := v.Get("cache_read_input_token_cost"); a.Type == gjson.Number && a.Float() >= 0 && a.Float() < 1 {
				r.read = a.Float()
			}
			if a := v.Get("cache_creation_input_token_cost"); a.Type == gjson.Number && a.Float() >= 0 && a.Float() < 1 {
				r.write = a.Float()
			}
			if _, ok := rates[name]; !ok || name == key {
				rates[name] = r
			}
			return true
		})
	}
	return rates
}

type totals struct{ Input, Output, Prompts int64 }
type machine struct {
	Name            string
	Local           bool
	Tokens, Prompts int64
}
type year struct {
	Machines                       map[string]*machine
	Models                         map[string]*totals
	Sources                        map[string]bool
	Prompts, Turns, Settled, Tasks [][]any
	Spend                          map[string]float64
	Daily                          map[int64]float64
	Since                          int64
	Missing                        int
	Days                           map[string]bool
}
type snapshot struct {
	Years                 map[int]*year
	Issues                map[string]int
	Files, Imported, Rows int
	Notice                string
}

func summarize(local, extra *ledger, notice string) snapshot {
	l := newLedger()
	l.merge(local)
	l.merge(extra)
	out := snapshot{map[int]*year{}, l.issues, local.files, extra.files, len(l.rows), notice}
	home, _ := os.UserHomeDir()
	rate := prices(home)
	for _, r := range l.visible() {
		t := time.UnixMilli(r.At).In(time.Local)
		yr := t.Year()
		y := out.Years[yr]
		if y == nil {
			y = &year{Machines: map[string]*machine{}, Models: map[string]*totals{}, Sources: map[string]bool{}, Spend: map[string]float64{}, Daily: map[int64]float64{}, Days: map[string]bool{}}
			out.Years[yr] = y
		}
		y.Sources[r.Source] = true
		if r.Kind == "prompt" || r.Kind == "usage" {
			if r.Device != "" {
				m := y.Machines[r.Machine]
				if m == nil {
					m = &machine{Name: r.Device, Local: r.Machine == localMachine}
					y.Machines[r.Machine] = m
				}
				m.Tokens += r.total()
				if r.Kind == "prompt" {
					m.Prompts++
				}
			}
			if r.Kind == "prompt" {
				if len(y.Prompts) == 0 {
					clear(y.Days)
				}
				d := t
				if t.Hour() < 6 && t.YearDay() > 1 {
					d = t.AddDate(0, 0, -1)
				}
				y.Days[d.Format("2006-01-02")] = true
			} else if len(y.Prompts) == 0 {
				y.Days[t.Format("2006-01-02")] = true
			}
			if y.Models[r.Model] == nil {
				y.Models[r.Model] = &totals{}
			}
		}
		switch r.Kind {
		case "usage":
			tot := y.Models[r.Model]
			tot.Input += r.Input
			tot.Output += r.Output
			if p, ok := rate[r.Model]; ok {
				usd := float64(r.Input-r.Cached-r.Write)*p.input + float64(r.Output)*p.output + float64(r.Cached)*p.read + float64(r.Write)*p.write
				if y.Since == 0 || r.At < y.Since {
					y.Since = r.At
				}
				y.Spend[r.Model] += usd
				d := t
				if t.Hour() < 6 && t.YearDay() > 1 {
					d = t.AddDate(0, 0, -1)
				}
				y.Daily[time.Date(yr, d.Month(), d.Day(), 0, 0, 0, 0, time.UTC).UnixMilli()] += usd
			} else {
				y.Missing++
			}
		case "prompt":
			y.Models[r.Model].Prompts++
			y.Prompts = append(y.Prompts, []any{r.Thread, r.At, r.Model, r.Phone})
		case "turn":
			end := min(r.End, time.Date(yr+1, 1, 1, 0, 0, 0, 0, time.Local).UnixMilli())
			y.Turns = append(y.Turns, []any{r.Thread, r.At, end})
		case "settled":
			y.Settled = append(y.Settled, []any{r.Thread, r.At})
		case "task":
			y.Tasks = append(y.Tasks, []any{r.Thread, r.At, r.Model, r.Target})
		}
	}
	for key, y := range out.Years {
		if len(y.Models) == 0 {
			delete(out.Years, key)
		}
	}
	return out
}
