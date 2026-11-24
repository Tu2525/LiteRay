package store

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOpenToleratesBOMAndFillsDefaults(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.json")
	os.WriteFile(p, []byte("\xef\xbb\xbf{\"mode\":\"proxy_only\",\"apps\":[{\"exe\":\"a.exe\"}]}"), 0o600)
	s, err := Open(p)
	if err != nil {
		t.Fatal(err)
	}
	c := s.Get()
	if c.Mode != ModeProxyOnly || len(c.Apps) != 1 || c.Stack != "mixed" || c.DirectDNS != "8.8.8.8" {
		t.Fatalf("got %+v", c)
	}
	if err := s.Update(func(c *Config) { c.Active = "x" }); err != nil {
		t.Fatal(err)
	}
	s2, err := Open(p)
	if err != nil || s2.Get().Active != "x" {
		t.Fatalf("round trip: %v %+v", err, s2.Get())
	}
}
