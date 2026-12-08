package config

import (
	"os"
	"path/filepath"
	"testing"
)

// isolateCache points os.UserCacheDir at a temp directory for the test.
func isolateCache(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(dir, "cache"))
	p, err := sessionPath()
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestSessionsAreKeptPerHost(t *testing.T) {
	isolateCache(t)
	if err := SaveSession("192.168.88.1", "main-tok"); err != nil {
		t.Fatal(err)
	}
	if err := SaveSession("http://192.168.88.157/", "node-tok"); err != nil {
		t.Fatal(err)
	}
	if got, _ := LoadSession("http://192.168.88.1"); got != "main-tok" {
		t.Fatalf("main token = %q, want main-tok", got)
	}
	if got, _ := LoadSession("192.168.88.157"); got != "node-tok" {
		t.Fatalf("node token = %q, want node-tok", got)
	}

	if err := ClearSession("192.168.88.157"); err != nil {
		t.Fatal(err)
	}
	if got, _ := LoadSession("192.168.88.157"); got != "" {
		t.Fatalf("node token after clear = %q, want empty", got)
	}
	if got, _ := LoadSession("192.168.88.1"); got != "main-tok" {
		t.Fatalf("main token after clearing node = %q, want main-tok", got)
	}
}

func TestClearingLastSessionRemovesFile(t *testing.T) {
	p := isolateCache(t)
	if err := SaveSession("192.168.88.1", "tok"); err != nil {
		t.Fatal(err)
	}
	if err := ClearSession("192.168.88.1"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p); !os.IsNotExist(err) {
		t.Fatalf("session file still exists after clearing the last host: %v", err)
	}
}

func TestLegacySingleHostSessionIsRead(t *testing.T) {
	p := isolateCache(t)
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		t.Fatal(err)
	}
	legacy := `{"host":"http://192.168.88.1","token":"old-tok","updated_at":"2026-01-01T00:00:00Z"}`
	if err := os.WriteFile(p, []byte(legacy), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, _ := LoadSession("192.168.88.1"); got != "old-tok" {
		t.Fatalf("legacy token = %q, want old-tok", got)
	}
	// Saving another host migrates the file and keeps the legacy entry.
	if err := SaveSession("192.168.88.157", "node-tok"); err != nil {
		t.Fatal(err)
	}
	if got, _ := LoadSession("192.168.88.1"); got != "old-tok" {
		t.Fatalf("legacy token after migration = %q, want old-tok", got)
	}
	if got, _ := LoadSession("192.168.88.157"); got != "node-tok" {
		t.Fatalf("node token after migration = %q, want node-tok", got)
	}
}
