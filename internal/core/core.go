package core

import (
	"bufio"
	"context"
	stdjson "encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
	"sync"

	box "github.com/sagernet/sing-box"
	"github.com/sagernet/sing-box/experimental/deprecated"
	"github.com/sagernet/sing-box/include"
	"github.com/sagernet/sing-box/log"
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing/common/json"
	"github.com/sagernet/sing/service"
)

// LogFunc receives one sing-box log line.
type LogFunc func(line string)

var (
	logOnce sync.Once
	logMu   sync.Mutex
	logFn   LogFunc
)

// SetLogger routes sing-box output (written to stderr) to fn. sing-box picks
// up os.Stderr when a box is created, so we swap it for a pipe once.
func SetLogger(fn LogFunc) {
	logMu.Lock()
	logFn = fn
	logMu.Unlock()
	logOnce.Do(func() {
		r, w, err := os.Pipe()
		if err != nil {
			return
		}
		os.Stderr = w
		go func() {
			sc := bufio.NewScanner(r)
			sc.Buffer(make([]byte, 64*1024), 64*1024)
			for sc.Scan() {
				logMu.Lock()
				f := logFn
				logMu.Unlock()
				if f != nil {
					f(ansi.ReplaceAllString(sc.Text(), ""))
				}
			}
		}()
	})
}

var ansi = regexp.MustCompile("\x1b\\[[0-9;]*m") // sing-box always colors stderr


func newContext() context.Context {
	return include.Context(service.ContextWith(context.Background(), deprecated.NewStderrManager(log.StdLogger())))
}

// Instance is a running sing-box.
type Instance struct {
	Box    *box.Box
	cancel context.CancelFunc
	pc     *proxyCounter
}

// Start parses and starts a config map.
func Start(cfg map[string]any) (*Instance, error) {
	raw, err := stdjson.Marshal(cfg)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(newContext())
	opts, err := json.UnmarshalExtendedContext[option.Options](ctx, raw)
	if err != nil {
		cancel()
		return nil, fmt.Errorf("config: %w", err)
	}
	b, err := box.New(box.Options{Context: ctx, Options: opts})
	if err != nil {
		cancel()
		return nil, err
	}
	pc := new(proxyCounter)
	b.Router().AppendTracker(pc)
	if err := b.Start(); err != nil {
		b.Close()
		cancel()
		return nil, err
	}
	return &Instance{Box: b, cancel: cancel, pc: pc}, nil
}

// Check validates a config without starting it.
func Check(cfg map[string]any) error {
	raw, err := stdjson.Marshal(cfg)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(newContext())
	defer cancel()
	opts, err := json.UnmarshalExtendedContext[option.Options](ctx, raw)
	if err != nil {
		return err
	}
	b, err := box.New(box.Options{Context: ctx, Options: opts})
	if err != nil {
		return err
	}
	return b.Close()
}

func (i *Instance) Close() {
	if i == nil {
		return
	}
	i.Box.Close()
	i.cancel()
}

// DefaultInterface is the physical NIC sing-box is binding to.
func (i *Instance) DefaultInterface() string {
	if i == nil {
		return ""
	}
	if m := i.Box.Network().InterfaceMonitor(); m != nil {
		if d := m.DefaultInterface(); d != nil {
			return d.Name
		}
	}
	return ""
}

// ShortError trims sing-box's long cause chains for display.
func ShortError(err error) string {
	s := err.Error()
	if len(s) > 300 {
		s = s[:300] + "…"
	}
	return strings.TrimSpace(s)
}
