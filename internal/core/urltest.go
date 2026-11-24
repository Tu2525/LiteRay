package core

import (
	"context"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"literay/internal/link"
	"literay/internal/store"

	M "github.com/sagernet/sing/common/metadata"
)

const testURL = "https://www.gstatic.com/generate_204"

// Result of one latency test: Ms > 0 on success, else Err is set.
type Result struct {
	Ms  int
	Err string
}

// URLTest tests servers 5 at a time through a temporary sing-box. active is
// the running TUN instance (may be nil) so tests can bind to the real NIC.
// onResult is called per server as results arrive.
func URLTest(cfg store.Config, servers []link.Server, active *Instance, onResult func(i int, r Result)) error {
	if len(servers) == 0 {
		return nil
	}
	conf, err := BuildTest(cfg, servers, active.DefaultInterface())
	if err != nil {
		return err
	}
	inst, err := Start(conf)
	if err != nil {
		return err
	}
	defer inst.Close()

	sem := make(chan struct{}, 5)
	var wg sync.WaitGroup
	for i := range servers {
		ob, ok := inst.Box.Outbound().Outbound("t" + strconv.Itoa(i))
		if !ok {
			onResult(i, Result{Err: "not created"})
			continue
		}
		wg.Add(1)
		sem <- struct{}{}
		go func(i int) {
			defer func() { <-sem; wg.Done() }()
			tr := &http.Transport{
				DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
					return ob.DialContext(ctx, network, M.ParseSocksaddr(addr))
				},
				DisableKeepAlives: true,
			}
			defer tr.CloseIdleConnections()
			c := &http.Client{Transport: tr, Timeout: 8 * time.Second}
			start := time.Now()
			resp, err := c.Get(testURL)
			if err != nil {
				onResult(i, Result{Err: "timeout"})
				return
			}
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			ms := int(time.Since(start).Milliseconds())
			if ms < 1 {
				ms = 1
			}
			onResult(i, Result{Ms: ms})
		}(i)
	}
	wg.Wait()
	return nil
}

// DownloadEgyptRules fetches the geoip-eg rule-set into dataDir.
func DownloadEgyptRules(dataDir string) error {
	const u = "https://raw.githubusercontent.com/SagerNet/sing-geoip/rule-set/geoip-eg.srs"
	c := &http.Client{Timeout: 30 * time.Second}
	resp, err := c.Get(u)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return &httpError{resp.Status}
	}
	path := EgyptRuleFile(dataDir)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

type httpError struct{ status string }

func (e *httpError) Error() string { return "download failed: " + e.status }
