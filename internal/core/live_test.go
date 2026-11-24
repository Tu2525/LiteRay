package core

import (
	"os"
	"testing"

	"literay/internal/link"
	"literay/internal/store"
)

// Live test against a real server; runs only when LITERAY_LIVE holds a share link.
func TestURLTestLive(t *testing.T) {
	live := os.Getenv("LITERAY_LIVE")
	if live == "" {
		t.Skip("set LITERAY_LIVE=<share link> to hit a real server")
	}
	good, err := link.Parse(live)
	if err != nil {
		t.Fatal(err)
	}
	bad, _ := link.Parse("vless://11111111-2222-4333-8444-555555555555@192.0.2.1:443?security=tls#unreachable")
	got := map[int]Result{}
	err = URLTest(*store.Defaults(), []link.Server{good, bad}, nil, func(i int, r Result) { got[i] = r })
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("sample: %+v, unreachable: %+v", got[0], got[1])
	if got[0].Ms <= 0 {
		t.Fatalf("real server failed: %+v", got[0])
	}
	if got[1].Err == "" {
		t.Fatalf("unreachable server should fail: %+v", got[1])
	}
}
