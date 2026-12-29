package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Keep aliases short, printable and safe as the first character of a CSV cell.
var deviceLabel = regexp.MustCompile(`^[\p{L}\p{N}][\p{L}\p{N} ._·()（）-]{0,31}$`)

func validLabel(name string) bool {
	return name == strings.TrimSpace(name) && deviceLabel.MatchString(name)
}

type namePrompt struct {
	ID, File string
	Rows     int
}

type importBatch struct {
	data    *ledger
	missing []namePrompt
}

func newBatch() *importBatch { return &importBatch{data: newLedger()} }

// Old exports have no device identifier. Identify the set of events, not the
// file path, so copying or sorting an export doesn't make a new computer.
func (b *importBatch) addCSV(part *ledger, filename string) {
	var keys []string
	legacy := hash("legacy")
	for id, e := range part.rows {
		if e.Machine == legacy {
			keys = append(keys, id)
		}
	}
	if len(keys) > 0 {
		sort.Strings(keys)
		h := sha256.New()
		for _, id := range keys {
			h.Write([]byte(id))
		}
		group := hash("import", string(h.Sum(nil)))
		for _, id := range keys {
			e := part.rows[id]
			e.Machine = group
			part.rows[id] = e
		}
	}
	counts := map[string]int{}
	for _, e := range part.rows {
		if e.Device == "" {
			counts[e.Machine]++
		}
	}
	ids := make([]string, 0, len(counts))
	for id := range counts {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		b.missing = append(b.missing, namePrompt{id, filepath.Base(filename), counts[id]})
	}
	b.data.merge(part)
	b.data.files++
}

func aliasPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "AgentYear", "device-names.json")
}
func readNames(path string) map[string]string {
	names := map[string]string{}
	if f, err := os.Stat(path); err == nil && f.Size() <= 4<<20 {
		if data, err := os.ReadFile(path); err == nil {
			_ = json.Unmarshal(data, &names)
		}
	}
	clean := map[string]string{}
	for id, v := range names {
		if digest.MatchString(id) && validLabel(v) {
			clean[id] = v
		}
	}
	return clean
}
func saveNames(path string, names map[string]string) error {
	data, err := json.Marshal(names)
	if err != nil {
		return err
	}
	if path == "" || len(data) > 4<<20 {
		return fmt.Errorf("无法保存电脑名称")
	}
	if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".names-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

func (b *importBatch) resolve(known map[string]string, existing ...*ledger) {
	if len(b.missing) == 0 {
		return
	}
	labels := map[string]string{}
	for id, name := range known {
		labels[id] = name
	}
	for _, l := range append(existing, b.data) {
		for _, e := range l.rows {
			if e.Device != "" {
				labels[e.Machine] = e.Device
			}
		}
	}
	unresolved := map[string]bool{}
	for k, e := range b.data.rows {
		if e.Device != "" {
			continue
		}
		for _, other := range existing {
			if prev, ok := other.rows[k]; ok && prev.Device != "" {
				e.Device, e.Machine = prev.Device, prev.Machine
				b.data.rows[k] = e
				break
			}
		}
		if e.Device != "" {
			continue
		}
		if v := labels[e.Machine]; v != "" {
			e.Device = v
			b.data.rows[k] = e
		} else {
			unresolved[e.Machine] = true
		}
	}
	prompts := b.missing[:0]
	for _, p := range b.missing {
		if unresolved[p.ID] {
			prompts = append(prompts, p)
			delete(unresolved, p.ID)
		}
	}
	b.missing = prompts
}

func (b *importBatch) nameDevices(answers map[string]string, path string) error {
	saved := readNames(path)
	for _, p := range b.missing {
		name := strings.TrimSpace(answers[p.ID])
		if !validLabel(name) {
			return fmt.Errorf("请检查电脑名称后再保存。")
		}
		saved[p.ID] = name
	}
	if err := saveNames(path, saved); err != nil {
		return fmt.Errorf("电脑名称未能保存，请检查写入权限后重试。")
	}
	b.resolve(saved)
	return nil
}

func (b *importBatch) commit(to *ledger) string {
	n := len(to.rows)
	upgraded := false
	for k, e := range b.data.rows {
		if old, ok := to.rows[k]; ok && old.Device == "" && e.Device != "" {
			upgraded = true
			break
		}
	}
	to.merge(b.data)
	if upgraded && len(to.rows) == n {
		return "已为原有记录补充电脑名称。"
	}
	if len(to.rows) == n {
		return "没有新增记录，已保留原有数据。"
	}
	return "合并完成，重复记录只统计一次。"
}

func addFiles(paths []string, ctx context.Context) *importBatch {
	b := newBatch()
	for _, path := range paths {
		if ctx.Err() != nil {
			break
		}
		info, err := os.Stat(path)
		if err != nil {
			b.data.warn("所选文件无法读取")
			continue
		}
		switch {
		case info.IsDir():
			s := &scan{seen: map[string]bool{}, issues: newLedger()}
			s.walk(path, "")
			b.data.merge(s.run(ctx, progress))
		case !info.Mode().IsRegular():
			continue
		case strings.ToLower(filepath.Ext(path)) == ".csv":
			if info.Size() > 256<<20 {
				b.data.warn("CSV 超过 256 MB")
				continue
			}
			f, err := os.Open(path)
			if err != nil {
				b.data.warn("CSV 无法打开")
				continue
			}
			part := newLedger()
			err = part.readCSV(f)
			f.Close()
			if err != nil {
				b.data.warn("CSV 格式不符或文件不完整")
			}
			b.addCSV(part, path)
		}
	}
	return b
}
