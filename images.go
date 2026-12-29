package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"image/png"
	"io"
	"regexp"
	"strings"
	"time"
)

var slideID = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9]{0,31}$`)

func saveAllImages(path, payload string, pickerErr error) {
	message(map[string]string{"imageExport": imageExportResult(path, payload, pickerErr)})
}

func imageExportResult(path, payload string, pickerErr error) string {
	if pickerErr != nil {
		return "failed"
	}
	if path == "" {
		return "cancelled"
	}
	if err := writeAtomically(path, func(w io.Writer) error { return writeImageZIP(w, payload) }); err != nil {
		return "failed"
	}
	return "saved"
}

func validPagePNG(data []byte) bool {
	// Bound the pixel allocation before decoding. The largest share card is 3200×1800.
	const maxSide, maxPixels = 4096, 4096 * 2160
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width > maxSide || cfg.Height > maxSide || cfg.Width*cfg.Height > maxPixels {
		return false
	}
	// Decode through IEND to verify the image data and checksums.
	r := bytes.NewReader(data)
	_, err = png.Decode(r)
	return err == nil && r.Len() == 0
}

// Decode one page at a time. PNGs are already compressed, so store them as-is.
func writeImageZIP(dst io.Writer, payload string) error {
	invalid := errors.New("invalid image export")
	if len(payload) > 64_000_000 {
		return invalid
	}
	dec := json.NewDecoder(strings.NewReader(payload))
	if token, err := dec.Token(); err != nil || token != json.Delim('[') {
		return invalid
	}
	archive := zip.NewWriter(dst)
	now := time.Now()
	count := 0
	for dec.More() {
		count++
		var page struct {
			ID  string `json:"id"`
			PNG []byte `json:"png"`
		}
		if count > 20 || dec.Decode(&page) != nil || !slideID.MatchString(page.ID) || len(page.PNG) > 18_000_000 {
			return invalid
		}
		if !validPagePNG(page.PNG) {
			return invalid
		}
		entry, err := archive.CreateHeader(&zip.FileHeader{
			Name:     fmt.Sprintf("%02d-%s.png", count, page.ID),
			Method:   zip.Store,
			Modified: now,
		})
		if err != nil {
			return err
		}
		if _, err := entry.Write(page.PNG); err != nil {
			return err
		}
	}
	if token, err := dec.Token(); count == 0 || err != nil || token != json.Delim(']') {
		return invalid
	}
	if _, err := dec.Token(); err != io.EOF {
		return invalid
	}
	return archive.Close()
}
