package main

import (
	"bufio"
	"encoding/csv"
	"errors"
	"io"
	"strconv"
	"strings"
)

func cursorHeader(head string) map[string]int {
	columns, err := csv.NewReader(strings.NewReader(head)).Read()
	if err != nil {
		return nil
	}
	fields := map[string]int{}
	for i, s := range columns {
		fields[strings.ToLower(strings.TrimSpace(s))] = i
	}
	for _, k := range []string{"date", "model", "total tokens", "output tokens", "cache read"} {
		if _, ok := fields[k]; !ok {
			return nil
		}
	}
	return fields
}
func (l *ledger) cursorCSV(r *bufio.Reader, f map[string]int) error {
	seen := map[string]int64{}
	for count := 0; count < limit; count++ {
		line, err := r.ReadSlice('\n')
		if err != nil && err != io.EOF {
			return err
		}
		if len(line) == 0 {
			return nil
		}
		fields, problem := csv.NewReader(strings.NewReader(string(line))).Read()
		if problem != nil {
			l.warn("Grok Build CSV 无效行")
			continue
		}
		value := func(key string) string {
			if i, ok := f[key]; ok && i < len(fields) {
				return strings.TrimSpace(fields[i])
			}
			return ""
		}
		parse := func(key string) int64 {
			v := strings.ReplaceAll(value(key), ",", "")
			if v == "" {
				return 0
			}
			i, err := strconv.ParseInt(v, 10, 64)
			if err != nil || i < 0 || i > 1e10 {
				return -1
			}
			return i
		}
		at := millis(value("date"))
		name := model(value("model"))
		total, o, c, w := parse("total tokens"), parse("output tokens"), parse("cache read"), parse("input (w/ cache write)")
		if total <= 0 || o < 0 || c < 0 || w < 0 || o+c > total || at <= 0 {
			l.warn("Grok Build CSV 用量或时间异常")
			continue
		}
		if w+c+o > total {
			w = 0
		}
		base := hash("cursor_csv", num(at), name, num(total), num(o), num(c))
		seen[base]++
		key := hash(base, num(seen[base]))
		l.put(event{ID: key, Machine: hash("legacy"), Session: key, Thread: key, Source: "cursor_csv", Kind: "usage", Model: name, At: at, Input: total - o, Output: o, Cached: c, Write: w})
	}
	return errors.New("Grok Build CSV 超过读取上限")
}
