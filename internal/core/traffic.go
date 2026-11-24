package core

import (
	"context"
	"net"
	"sync/atomic"

	"github.com/sagernet/sing-box/adapter"
	tun "github.com/sagernet/sing-tun"
	"github.com/sagernet/sing/common/bufio"
	N "github.com/sagernet/sing/common/network"
)

// ProxyTag is the outbound whose bytes count as server usage.
const ProxyTag = "proxy"

// proxyCounter counts bytes routed to the proxy outbound only (direct and
// bypassed traffic is not counted). Upload is what apps send.
type proxyCounter struct {
	up, down atomic.Int64
}

var _ adapter.ConnectionTracker = (*proxyCounter)(nil)

func (p *proxyCounter) RoutedConnection(_ context.Context, conn net.Conn, _ adapter.InboundContext, _ adapter.Rule, ob adapter.Outbound) net.Conn {
	if ob == nil || ob.Tag() != ProxyTag {
		return conn
	}
	return bufio.NewInt64CounterConn(conn, []*atomic.Int64{&p.up}, []*atomic.Int64{&p.down})
}

func (p *proxyCounter) RoutedPacketConnection(_ context.Context, conn N.PacketConn, _ adapter.InboundContext, _ adapter.Rule, ob adapter.Outbound) N.PacketConn {
	if ob == nil || ob.Tag() != ProxyTag {
		return conn
	}
	return bufio.NewInt64CounterPacketConn(conn, []*atomic.Int64{&p.up}, nil, []*atomic.Int64{&p.down}, nil)
}

func (p *proxyCounter) RoutedFlow(_ context.Context, _ adapter.InboundContext, _ adapter.Rule, ob adapter.Outbound) tun.FlowTracker {
	if ob == nil || ob.Tag() != ProxyTag {
		return nil
	}
	return proxyFlow{p}
}

type proxyFlow struct{ p *proxyCounter }

func (f proxyFlow) AttachFlow(tun.FlowHandle)      {}
func (f proxyFlow) CountForward(n int)             { f.p.up.Add(int64(n)) }
func (f proxyFlow) CountReverse(n int)             { f.p.down.Add(int64(n)) }
func (f proxyFlow) FlowEstablished()               {}
func (f proxyFlow) CloseFlow(tun.FlowCloseReason) {}

// ProxyBytes returns total bytes through the proxy outbound since Start.
func (i *Instance) ProxyBytes() (up, down uint64) {
	if i == nil || i.pc == nil {
		return 0, 0
	}
	return uint64(i.pc.up.Load()), uint64(i.pc.down.Load())
}
