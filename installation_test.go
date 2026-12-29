package main

import (
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
)

func TestStarPromptOnce(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "AgentYear")
	var wins atomic.Int32
	var wg sync.WaitGroup
	for range 12 {
		wg.Go(func() {
			if claimStarPrompt(dir) {
				wins.Add(1)
			}
		})
	}
	wg.Wait()
	if wins.Load() != 1 {
		t.Fatalf("got %d invitations, want 1", wins.Load())
	}
	if claimStarPrompt(dir) {
		t.Fatal("reopening the same profile prompted again")
	}
	if !claimStarPrompt(t.TempDir()) {
		t.Fatal("a new profile should get its own invitation")
	}
}

func TestStarPromptRequiresPersistence(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if claimStarPrompt(file) {
		t.Fatal("cannot persist a marker under a regular file")
	}
}
