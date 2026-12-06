package mobile

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestParseAndBuild(t *testing.T) {
	out, err := ParseLinks("trojan://pw@example.net:443?sni=example.net#t1\nss://YWVzLTI1Ni1nY206cHc=@example.net:8388#s1\nnot a link")
	if err != nil {
		t.Fatal(err)
	}
	var servers []json.RawMessage
	if err := json.Unmarshal([]byte(out), &servers); err != nil || len(servers) != 2 {
		t.Fatalf("want 2 servers, got %d err=%v out=%s", len(servers), err, out)
	}
	cfg, err := BuildConfig("{}", string(servers[0]))
	if err != nil || !strings.Contains(cfg, `"tun"`) {
		t.Fatalf("bad config err=%v cfg=%.200s", err, cfg)
	}
	if _, err := BuildConfig("{}", "garbage"); err == nil {
		t.Fatal("want error for garbage server")
	}
}
