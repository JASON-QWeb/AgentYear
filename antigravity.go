package main

import (
	"database/sql"
	"encoding/binary"
	"github.com/tidwall/gjson"
	"path/filepath"
	"strings"
)

// Only the metadata fields of agy's step and generation protos are needed.
// Keep unknown length-delimited fields as slices until the current row is done.
type proto struct {
	integer map[int]int64
	data    map[int][][]byte
}

func fields(b []byte) proto {
	p := proto{}
	for len(b) > 0 {
		tag, n := binary.Uvarint(b)
		if n <= 0 || tag < 8 || tag>>3 > 1<<29 {
			return proto{}
		}
		b = b[n:]
		k := int(tag >> 3)
		switch tag & 7 {
		case 0:
			v, n := binary.Uvarint(b)
			if n <= 0 {
				return proto{}
			}
			if p.integer == nil {
				p.integer = map[int]int64{}
			}
			p.integer[k] = int64(v)
			b = b[n:]
		case 2:
			size, n := binary.Uvarint(b)
			if n <= 0 || size > uint64(len(b)-n) {
				return proto{}
			}
			b = b[n:]
			if p.data == nil {
				p.data = map[int][][]byte{}
			}
			p.data[k] = append(p.data[k], b[:size])
			b = b[size:]
		case 1, 5:
			size := 8
			if tag&7 == 5 {
				size = 4
			}
			if len(b) < size {
				return proto{}
			}
			b = b[size:]
		default:
			return proto{}
		}
	}
	return p
}
func (p proto) get(k int) []byte {
	if a := p.data[k]; len(a) > 0 {
		return a[0]
	}
	return nil
}
func (p proto) sub(k int) proto { return fields(p.get(k)) }
func (p proto) text(k int) string {
	b := p.get(k)
	if len(b) > 256 {
		return ""
	}
	return string(b)
}
func (p proto) time() int64 {
	if p.integer[1] < 1 || p.integer[1] > 1e10 {
		return 0
	}
	return p.integer[1]*1000 + p.integer[2]/1000000
}
func agyModel(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	name = strings.TrimPrefix(name, "model_")
	if strings.HasPrefix(name, "claude ") {
		parts := strings.Fields(name)
		if len(parts) > 2 && parts[1][0] >= '0' && parts[1][0] <= '9' {
			name = "claude-" + parts[2] + "-" + parts[1]
		}
	}
	return model(name)
}

var agyNames = map[int64]string{
	1535: "gemini-4-neon", 1466: "gemini-4-neon", 1468: "gemini-4-neon", 1530: "gemini-4-hydrogen", 1417: "gemini-4-argon", 1418: "gemini-4-argon", 246: "gemini-2.5-pro", 312: "gemini-2.5-flash", 313: "gemini-2.5-flash", 281: "claude-sonnet-4", 282: "claude-sonnet-4", 290: "claude-opus-4", 291: "claude-opus-4", 333: "claude-sonnet-4.5", 334: "claude-sonnet-4.5", 340: "claude-haiku-4.5", 341: "claude-haiku-4.5", 1026: "claude-opus-4.6", 1035: "claude-sonnet-4.6", 1016: "gemini-3.1-pro", 1036: "gemini-3.1-pro", 1037: "gemini-3.1-pro", 1018: "gemini-3-flash", 1020: "gemini-3.5-flash", 1071: "gemini-3.6-flash", 1072: "gemini-3.6-flash", 1073: "gemini-3.6-flash", 1298: "gemini-3.7-flash", 1299: "gemini-3.7-flash", 1300: "gemini-3.7-flash", 1318: "gemini-3.8-flash", 1319: "gemini-3.8-flash", 1320: "gemini-3.8-flash", 1322: "gemini-3.8-flash", 1402: "claude-opus-5.5", 1427: "gemini-4-carbon", 1437: "gemini-4-carbon", 1525: "gemini-4-hydrogen", 1526: "gemini-4-hydrogen", 1527: "gemini-4-hydrogen", 1532: "gemini-4-neon", 1533: "gemini-4-neon", 1537: "gemini-4-neon", 1667: "gemini-4-carbon", 1669: "gemini-4-hydrogen",
}

func (l *ledger) agy(path string) {
	l.database(path, func(db database) {
		s := newSession(l, "agy", stem(path))
		known := map[string]string{}
		learned := map[int64]string{}
		parse := func(idx int64, raw []byte, step bool, kind int) {
			p := fields(raw)
			var at int64
			var name string
			var id int64
			usageKey, retryKey := 9, 28
			if step {
				at = p.sub(8).time()
				if at == 0 {
					at = p.sub(1).time()
				}
				if kind == 14 {
					s.name = ""
					s.prompt(num(idx), at)
				}
				m := p.sub(24)
				name = pick(agyModel(m.text(12)), agyModel(m.text(8)))
				id = m.integer[1]
			} else {
				p = p.sub(1)
				at = p.sub(9).sub(4).time()
				name = pick(agyModel(p.text(19)), agyModel(p.text(21)))
				id = p.integer[3]
				usageKey, retryKey = 4, 17
			}
			if name != "" && id > 0 {
				learned[id] = name
			}
			uses := p.data[usageKey]
			for _, b := range p.data[retryKey] {
				uses = append(uses, fields(b).get(2))
			}
			for j, b := range uses {
				u := fields(b)
				n := u.integer
				s.name = pick(name, learned[n[1]], learned[id], agyNames[n[1]], agyNames[id])
				i, o, c, w := n[2], max(n[3], n[9]+n[10]), n[5], n[4]
				if i+o+c+w == 0 {
					continue
				}
				var keys []string
				for _, k := range []int{11, 12, 7} {
					if key := u.text(k); key != "" {
						keys = append(keys, num(int64(k))+":"+key)
					}
				}
				dedup := num(idx) + ":" + num(int64(j))
				if len(keys) > 0 {
					dedup = keys[0]
				}
				for _, key := range keys {
					if got := known[key]; got != "" {
						dedup = got
						break
					}
				}
				for _, key := range keys {
					known[key] = dedup
				}
				if at == 0 {
					continue
				}
				s.usage(dedup, at, i+c+w, o, c, w)
			}
		}
		if db.has("gen_metadata") {
			db.query("SELECT idx,data FROM gen_metadata WHERE length(data)<=8388608 ORDER BY idx", func(r *sql.Rows) {
				var idx int64
				var b []byte
				if r.Scan(&idx, &b) == nil {
					parse(idx, b, false, 0)
				}
			})
		}
		if db.has("steps") {
			db.query("SELECT idx,step_type,metadata FROM steps WHERE length(metadata)<=8388608 ORDER BY idx", func(r *sql.Rows) {
				var idx int64
				var k int
				var b []byte
				if r.Scan(&idx, &k, &b) == nil {
					parse(idx, b, true, k)
				}
			})
		}
		s.inferModels()
	})
}

func (l *ledger) agyTranscript(path string) {
	root := filepath.Dir(filepath.Dir(filepath.Dir(path)))
	s := newSession(l, "agy", filepath.Base(root))
	l.lines(path, func(b []byte) {
		x := gjson.ParseBytes(b)
		t := millis(x.Get("created_at").Str)
		key := x.Get("step_index").String()
		switch x.Get("type").Str {
		case "USER_INPUT":
			s.name = ""
			s.prompt(key, t)
		case "PLANNER_RESPONSE":
			s.name = agyModel(x.Get("model").Str)
			c := x.Get("cache_read_tokens").Int()
			s.usage(key, t, x.Get("input_tokens").Int()+c, x.Get("output_tokens").Int(), c, 0)
		}
	})
	s.inferModels()
}
