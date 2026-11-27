// Package store keeps LiteRay's settings in config.json next to the exe.
package store

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

type ServerEntry struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Link  string `json:"link"`
	SubID string `json:"sub_id,omitempty"`
}

type Sub struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	URL  string `json:"url"`
}

type App struct {
	Exe       string `json:"exe"`  // e.g. chrome.exe
	Path      string `json:"path"` // full path, used for icon and optional matching
	MatchPath bool   `json:"match_path"`
}

const (
	ModeBypass    = "bypass"     // selected apps go direct, rest proxied
	ModeProxyOnly = "proxy_only" // only selected apps proxied
)

type Config struct {
	Servers []ServerEntry `json:"servers"`
	Subs    []Sub         `json:"subs"`
	Active  string        `json:"active"`
	Apps    []App         `json:"apps"`
	Mode    string        `json:"mode"`
	// BypassSites are domains (and their subdomains) that always skip the proxy.
	BypassSites []string `json:"bypass_sites,omitempty"`

	Stack             string `json:"stack"`
	RemoteDNS         string `json:"remote_dns"`
	DirectDNS         string `json:"direct_dns"`
	EgyptDirect       bool   `json:"egypt_direct"`
	Autostart         bool   `json:"autostart"`
	AutoConnect       bool   `json:"auto_connect"`
	UpdateSubsOnStart bool   `json:"update_subs_on_start"`

	Theme  string `json:"theme,omitempty"`  // "system" (default), "light", "dark"
	Accent string `json:"accent,omitempty"` // "#rrggbb" seed color; "" = Windows accent

	// RingKB is the wintun ring size per direction (advanced; 0 = default).
	RingKB int `json:"ring_kb,omitempty"`
}

func Defaults() *Config {
	return &Config{
		Mode:      ModeBypass,
		Stack:     "mixed",
		RemoteDNS: "https://1.1.1.1/dns-query",
		DirectDNS: "8.8.8.8",
	}
}

// Store guards a Config and its file.
type Store struct {
	mu   sync.Mutex
	path string
	cfg  *Config
}

// Dir is the folder holding the exe (portable mode).
func Dir() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(exe)
}

func Open(path string) (*Store, error) {
	s := &Store{path: path, cfg: Defaults()}
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	b = bytes.TrimPrefix(b, []byte("\xef\xbb\xbf")) // BOM from Notepad/PowerShell edits
	if err := json.Unmarshal(b, s.cfg); err != nil {
		return nil, err
	}
	d := Defaults()
	if s.cfg.Mode == "" {
		s.cfg.Mode = d.Mode
	}
	if s.cfg.Stack == "" {
		s.cfg.Stack = d.Stack
	}
	if s.cfg.RemoteDNS == "" {
		s.cfg.RemoteDNS = d.RemoteDNS
	}
	if s.cfg.DirectDNS == "" {
		s.cfg.DirectDNS = d.DirectDNS
	}
	return s, nil
}

// Get returns a deep-enough copy safe to read without the lock.
func (s *Store) Get() Config {
	s.mu.Lock()
	defer s.mu.Unlock()
	c := *s.cfg
	c.Servers = append([]ServerEntry(nil), s.cfg.Servers...)
	c.Subs = append([]Sub(nil), s.cfg.Subs...)
	c.Apps = append([]App(nil), s.cfg.Apps...)
	c.BypassSites = append([]string(nil), s.cfg.BypassSites...)
	return c
}

// Update mutates the config under lock and saves it.
func (s *Store) Update(fn func(c *Config)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	fn(s.cfg)
	b, err := json.MarshalIndent(s.cfg, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func NewID() string {
	b := make([]byte, 6)
	rand.Read(b)
	return hex.EncodeToString(b)
}
