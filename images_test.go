package main

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testPNG(t *testing.T, width int) string {
	t.Helper()
	var data bytes.Buffer
	if err := png.Encode(&data, image.NewRGBA(image.Rect(0, 0, width, 2))); err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(data.Bytes())
}

func TestImageZIP(t *testing.T) {
	path := filepath.Join(t.TempDir(), "年度回顾.zip")
	a, b := testPNG(t, 2), testPNG(t, 3)
	payload := `[{"id":"models","png":"` + a + `"},{"id":"mainModel","png":"` + b + `"}]`
	if status := imageExportResult(path, payload, nil); status != "saved" {
		t.Fatal(status)
	}
	archive, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer archive.Close()
	if len(archive.File) != 2 {
		t.Fatal("unexpected entry count", len(archive.File))
	}
	for i, name := range []string{"01-models.png", "02-mainModel.png"} {
		file := archive.File[i]
		if file.Name != name {
			t.Fatalf("entry %d: %s", i, file.Name)
		}
		r, err := file.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(r)
		r.Close()
		if err != nil || base64.StdEncoding.EncodeToString(data) != []string{a, b}[i] {
			t.Fatalf("wrong PNG for %s: %v", name, err)
		}
	}
}

func TestImageZIPFailureKeepsExistingFile(t *testing.T) {
	dir := t.TempDir()
	path := write(t, dir, "year.zip", "original")
	page := `{"id":"finale","png":"` + testPNG(t, 2) + `"}`
	for _, payload := range []string{
		`[]`, `null`, `[{"id":"models","png":"invalid!"}]`,
		`[` + page + `,{"id":"models","png":"bm90IHBuZw=="}]`,
		`[` + strings.Replace(page, "finale", "../bad", 1) + `]`,
		`[` + strings.Repeat(page+",", 20) + page + `]`,
		`[` + page, `[` + page + `]null`,
	} {
		if status := imageExportResult(path, payload, nil); status != "failed" {
			t.Fatal("accepted invalid export", status)
		}
	}
	if status := imageExportResult("", "", nil); status != "cancelled" {
		t.Fatal(status)
	}
	if status := imageExportResult(path, "["+page+"]", os.ErrPermission); status != "failed" {
		t.Fatal(status)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "original" {
		t.Fatal("original file changed", err)
	}
	if files, err := os.ReadDir(dir); err != nil || len(files) != 1 {
		t.Fatal("temporary file left behind", err)
	}
}
