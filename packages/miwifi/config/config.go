package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	DefaultHost     = "http://192.168.31.1"
	keychainService = "miwifi-cli"
)

// Config holds persisted non-secret CLI settings.
type Config struct {
	Host string `json:"host"`
}

// Session caches the last valid LuCI stok per router host.
type Session struct {
	Host      string    `json:"host"`
	Token     string    `json:"token"`
	UpdatedAt time.Time `json:"updated_at"`
}

// NormalizeHost ensures the router host has a scheme and no trailing slash.
func NormalizeHost(raw string) string {
	h := strings.TrimSpace(raw)
	if h == "" {
		return DefaultHost
	}
	if !strings.Contains(h, "://") {
		h = "http://" + h
	}
	u, err := url.Parse(h)
	if err != nil {
		return strings.TrimRight(h, "/")
	}
	u.Path = strings.TrimRight(u.Path, "/")
	u.RawQuery = ""
	u.Fragment = ""
	return strings.TrimRight(u.String(), "/")
}

func configPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "miwifi", "config.json"), nil
}

func sessionPath() (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "miwifi", "session.json"), nil
}

// Load reads config from disk, returning defaults if it does not exist yet.
func Load() (Config, error) {
	cfg := Config{Host: DefaultHost}
	p, err := configPath()
	if err != nil {
		return cfg, nil
	}
	data, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return cfg, err
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("parse config %s: %w", p, err)
	}
	cfg.Host = NormalizeHost(cfg.Host)
	return cfg, nil
}

// Save writes config to disk.
func Save(cfg Config) error {
	cfg.Host = NormalizeHost(cfg.Host)
	p, err := configPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, append(data, '\n'), 0o600)
}

// LoadSession loads a cached token if it matches the target host.
func LoadSession(host string) (string, error) {
	host = NormalizeHost(host)
	p, err := sessionPath()
	if err != nil {
		return "", nil
	}
	data, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	var s Session
	if err := json.Unmarshal(data, &s); err != nil {
		return "", nil
	}
	if NormalizeHost(s.Host) != host {
		return "", nil
	}
	return strings.TrimSpace(s.Token), nil
}

// SaveSession persists the active LuCI stok with 0600 permissions.
func SaveSession(host, token string) error {
	host = NormalizeHost(host)
	p, err := sessionPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	s := Session{
		Host:      host,
		Token:     token,
		UpdatedAt: time.Now().UTC(),
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, append(data, '\n'), 0o600)
}

// ClearSession removes the cached session file.
func ClearSession() error {
	p, err := sessionPath()
	if err != nil {
		return err
	}
	if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// SavePassword stores the router admin password in the macOS Keychain.
func SavePassword(host, password string) error {
	if runtime.GOOS != "darwin" {
		return errors.New("keychain storage is only supported on macOS; set MIWIFI_PASSWORD instead")
	}
	host = NormalizeHost(host)
	cmd := exec.Command("security", "add-generic-password", "-U", "-s", keychainService, "-a", host, "-w", password)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("save password to keychain: %s (%w)", strings.TrimSpace(string(out)), err)
	}
	return nil
}

// LoadPassword retrieves the router admin password from the macOS Keychain.
func LoadPassword(host string) (string, error) {
	if runtime.GOOS != "darwin" {
		return "", errors.New("keychain storage is only supported on macOS")
	}
	host = NormalizeHost(host)
	cmd := exec.Command("security", "find-generic-password", "-s", keychainService, "-a", host, "-w")
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(out), "\r\n"), nil
}

// DeletePassword removes the router admin password from the macOS Keychain.
func DeletePassword(host string) error {
	if runtime.GOOS != "darwin" {
		return nil
	}
	host = NormalizeHost(host)
	cmd := exec.Command("security", "delete-generic-password", "-s", keychainService, "-a", host)
	if out, err := cmd.CombinedOutput(); err != nil {
		msg := strings.TrimSpace(string(out))
		if strings.Contains(msg, "could not be found") {
			return nil
		}
		return fmt.Errorf("delete password from keychain: %s (%w)", msg, err)
	}
	return nil
}
