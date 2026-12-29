package main

import (
	"crypto/rand"
	"os"
	"path/filepath"
)

// A per-install random identifier avoids exporting the computer or account name.
func installationHash(dir string) string {
	id := make([]byte, 32)
	rand.Read(id)
	path := filepath.Join(dir, "device-id")
	if os.MkdirAll(dir, 0700) == nil {
		if f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600); err == nil {
			_, _ = f.Write(id)
			f.Close()
		} else if data, err := os.ReadFile(path); err == nil && len(data) == len(id) {
			id = data
		}
	}
	return hash("agentyear", string(id))
}

// Save and share compete for the same marker, even across app instances.
// If the marker can't be persisted, skip the invitation instead of repeating it.
func claimStarPrompt(dir string) bool {
	if os.MkdirAll(dir, 0700) != nil {
		return false
	}
	f, err := os.OpenFile(filepath.Join(dir, "star-prompt-shown"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return false
	}
	return f.Close() == nil
}

func offerStar(action string) {
	if root, err := os.UserConfigDir(); err == nil && claimStarPrompt(filepath.Join(root, "AgentYear")) {
		message(map[string]string{"starPrompt": action})
	}
}
