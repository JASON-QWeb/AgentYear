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

func testPNG(t *testing.T, width, height int) []byte {
	t.Helper()
	var data bytes.Buffer
	if err := png.Encode(&data, image.NewGray(image.Rect(0, 0, width, height))); err != nil {
		t.Fatal(err)
	}
	return data.Bytes()
}

func testPage(id string, data []byte) string {
	return `{"id":"` + id + `","png":"` + base64.StdEncoding.EncodeToString(data) + `"}`
}

func TestImageZIP(t *testing.T) {
	path := filepath.Join(t.TempDir(), "年度回顾.zip")
	a, b := testPNG(t, 2400, 1500), testPNG(t, 3200, 1800)
	payload := "[" + testPage("mainModel", a) + "," + testPage("finale", b) + "]"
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
	for i, name := range []string{"01-mainModel.png", "02-finale.png"} {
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
		if err != nil || !bytes.Equal(data, [][]byte{a, b}[i]) {
			t.Fatalf("wrong PNG for %s: %v", name, err)
		}
	}
}

func TestImageZIPRejectsDamagedOrOversizedPNG(t *testing.T) {
	path := filepath.Join(t.TempDir(), "year.zip")
	data := testPNG(t, 16, 16)
	page := testPage("models", data)
	if status := imageExportResult(path, "["+page+"]", nil); status != "saved" {
		t.Fatal(status)
	}
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	badCRC := bytes.Clone(data)
	badCRC[len(badCRC)-13] ^= 1 // Last byte of the IDAT CRC, before the 12-byte IEND.
	for name, invalid := range map[string][]byte{
		"truncated":       data[:len(data)/2],
		"bad IDAT CRC":    badCRC,
		"missing IEND":    data[:len(data)-12],
		"trailing data":   append(bytes.Clone(data), 1),
		"too wide":        testPNG(t, 4097, 2),
		"too tall":        testPNG(t, 2, 4097),
		"too many pixels": testPNG(t, 3000, 3000),
	} {
		t.Run(name, func(t *testing.T) {
			// All of these pass header-only validation.
			if _, err := png.DecodeConfig(bytes.NewReader(invalid)); err != nil {
				t.Fatal(err)
			}
			payload := "[" + page + "," + testPage("finale", invalid) + "]"
			if status := imageExportResult(path, payload, nil); status != "failed" {
				t.Fatal(status)
			}
			if after, err := os.ReadFile(path); err != nil || !bytes.Equal(after, original) {
				t.Fatal("original ZIP changed", err)
			}
		})
	}
}

func TestImageZIPFailureKeepsExistingFile(t *testing.T) {
	dir := t.TempDir()
	path := write(t, dir, "year.zip", "original")
	page := testPage("finale", testPNG(t, 2, 2))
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
