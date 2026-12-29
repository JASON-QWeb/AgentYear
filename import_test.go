package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func deviceRow(k, id, label string) event {
	return event{ID: hash(k), Session: hash(k), Thread: hash(k), Source: "codex", Kind: "prompt", At: 1735700000000, Machine: id, Device: label}
}

func csvOf(t *testing.T, rows ...event) string {
	t.Helper()
	l := newLedger()
	for _, row := range rows {
		l.put(row)
	}
	var b bytes.Buffer
	if err := l.writeCSV(&b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestMissingDeviceBatch(t *testing.T) {
	home := t.TempDir()
	aliases := filepath.Join(home, "prefs", "device-names.json")
	a, b, c := hash("a"), hash("b"), hash("c")
	records := csvOf(t, deviceRow("1", a, ""), deviceRow("2", a, ""), deviceRow("3", b, "Windows PC"), deviceRow("4", c, ""))
	file := write(t, home, "work.csv", records)
	load := func() *importBatch {
		batch := addFiles([]string{file, file}, context.Background())
		batch.resolve(readNames(aliases))
		return batch
	}
	// Discarded batches do not alter the ledger or write names.
	target := newLedger()
	batch := load()
	if len(batch.missing) != 2 || batch.missing[0].File != "work.csv" || len(target.rows) != 0 {
		t.Fatal(batch.missing)
	}
	for _, bad := range []string{"", " =cmd", "@formula", "a\nb", "local/path", "+", strings.Repeat("机", 33)} {
		if err := batch.nameDevices(map[string]string{a: "Home", c: bad}, aliases); err == nil {
			t.Fatal("accepted invalid name", bad)
		}
	}
	if _, err := os.Stat(aliases); !os.IsNotExist(err) {
		t.Fatal("invalid import persisted")
	}
	if err := batch.nameDevices(map[string]string{a: "  书房电脑  ", c: "Studio-PC 2"}, aliases); err != nil {
		t.Fatal(err)
	}
	if len(batch.missing) != 0 {
		t.Fatal(batch.missing)
	}
	batch.commit(target)
	same := load()
	if len(same.missing) != 0 {
		t.Fatal("saved names not restored")
	}
	same.commit(target)
	original, _ := os.ReadFile(file)
	if string(original) != records {
		t.Fatal("source CSV changed")
	}
	saved, _ := os.ReadFile(aliases)
	if strings.Contains(string(saved), "work.csv") || strings.Contains(string(saved), hash("1")) {
		t.Fatal("stored import details")
	}
	var out bytes.Buffer
	if err := target.writeCSV(&out); err != nil {
		t.Fatal(err)
	}
	another := newLedger()
	if err := another.readCSV(&out); err != nil {
		t.Fatal(err)
	}
	year := summarize(another, newLedger(), "").Years[2025]
	if len(another.rows) != 4 || len(year.Machines) != 3 || year.Machines[a].Name != "书房电脑" || year.Machines[c].Name != "Studio-PC 2" || year.Machines[b].Name != "Windows PC" {
		t.Fatal(year)
	}
}

func TestLegacyCSVDeviceGrouping(t *testing.T) {
	home := t.TempDir()
	aliases := filepath.Join(home, "names.json")
	id := hash("old")
	body := csvOf(t, deviceRow("a", id, "Mac"), deviceRow("b", id, "Mac"))
	old := strings.ReplaceAll(strings.Replace(body, header, oldHeader, 1), ","+id+",Mac", "")
	lines := strings.Split(old, "\r\n")
	files := []string{
		write(t, home, "one.csv", old),
		write(t, home, "renamed.csv", strings.Join([]string{lines[0], lines[2], lines[1]}, "\n")),
		write(t, home, "cursor.csv", "Date,Model,Cache Read,Output Tokens,Total Tokens\n2025-01-01T01:00:02Z,deepseek-v4-flash,80,3,103\n"),
	}
	batch := addFiles(files, context.Background())
	batch.resolve(nil)
	if len(batch.missing) != 2 {
		t.Fatal(batch.missing)
	}
	ans := map[string]string{}
	for _, p := range batch.missing {
		ans[p.ID] = p.File + " 电脑"
	}
	if err := batch.nameDevices(ans, aliases); err != nil {
		t.Fatal(err)
	}
	for _, e := range batch.data.rows {
		if e.Device == "" || e.Machine == localMachine || e.Machine == hash("legacy") {
			t.Fatal("unassigned imported row")
		}
	}
	again := addFiles(files[1:], context.Background())
	again.resolve(readNames(aliases))
	if len(again.missing) != 0 || len(again.data.rows) != 3 {
		t.Fatal("renamed file not recognised")
	}
	short := strings.ReplaceAll(strings.Replace(body, header, shortHeader+",machine_hash", 1), ",Mac\r\n", "\r\n")
	missing := addFiles([]string{write(t, home, "missing.csv", short)}, context.Background())
	missing.resolve(nil)
	if len(missing.missing) != 1 || missing.missing[0].ID != id {
		t.Fatal(missing.missing)
	}
}

func TestWindowsInstallationIdentity(t *testing.T) {
	dir := t.TempDir()
	id := installationHash(dir)
	if id != installationHash(dir) || id == installationHash(t.TempDir()) || !digest.MatchString(id) {
		t.Fatal("unstable device id")
	}
}

func TestSkippedDeviceCanBeNamedLater(t *testing.T) {
	home := t.TempDir()
	key := hash("computer")
	row := deviceRow("prompt", key, "")
	path := write(t, home, "no-name.csv", csvOf(t, row))
	target := newLedger()
	load := func() *importBatch {
		b := addFiles([]string{path}, context.Background())
		b.resolve(nil, target)
		return b
	}
	load().commit(target)
	if len(summarize(target, newLedger(), "").Years[2025].Machines) != 0 {
		t.Fatal("invented a computer")
	}
	b := load()
	if len(b.missing) != 1 {
		t.Fatal("missing prompt")
	}
	if err := b.nameDevices(map[string]string{key: "Studio"}, filepath.Join(home, "names.json")); err != nil {
		t.Fatal(err)
	}
	b.commit(target)
	if len(target.rows) != 1 || target.rows[row.ID].Device != "Studio" || len(load().missing) != 0 {
		t.Fatal("failed to enrich existing event")
	}
	other := deviceRow("prompt", hash("different"), "")
	duplicate := addFiles([]string{write(t, home, "duplicate.csv", csvOf(t, other))}, context.Background())
	duplicate.resolve(nil, target)
	if len(duplicate.missing) != 0 {
		t.Fatal("fully known batch should not ask")
	}
}
