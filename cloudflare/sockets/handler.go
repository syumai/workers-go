package sockets

import (
	"context"
	"net"
	"net/netip"
	"syscall/js"
	"time"

	"github.com/syumai/workers-go/internal/jsutil"
)

//go:wasmimport workers ready
func ready()

// Handle serves inbound TCP connections delivered to the Worker's connect
// handler. Each connection gets its own Wasm instance. The connection is
// closed when h returns, and a non-nil error rejects the handler promise.
func Handle(h func(net.Conn) error) {
	HandleNonBlock(h)
	ready()
	select {}
}

// HandleNonBlock registers a TCP handler without signalling readiness.
// Use it before workers.Serve when the Worker also serves HTTP.
func HandleNonBlock(h func(net.Conn) error) {
	if h == nil {
		panic("sockets: nil TCP handler")
	}
	registerHandler(func(conn *Socket) error { return h(conn) })
}

func registerHandler(h func(*Socket) error) {
	jsutil.RegisterAsyncHandler("handleConnect", 1, func(args []js.Value) (js.Value, error) {
		socket := args[0]
		info, err := jsutil.AwaitPromise(socket.Get("opened"))
		if err != nil {
			return js.Undefined(), err
		}
		conn := newSocket(context.Background(), socket, time.Time{}, time.Time{})
		defer conn.Close()
		// HTTP servers call Addr.String even when the runtime omits an address.
		conn.localAddr = parseAddr(jsutil.MaybeString(info.Get("localAddress")))
		conn.remoteAddr = parseAddr(jsutil.MaybeString(info.Get("remoteAddress")))
		return js.Undefined(), h(conn)
	})
}

func parseAddr(address string) net.Addr {
	if ap, err := netip.ParseAddrPort(address); err == nil {
		return net.TCPAddrFromAddrPort(ap)
	}
	return tcpAddr(address)
}

type tcpAddr string

func (a tcpAddr) Network() string { return "tcp" }
func (a tcpAddr) String() string  { return string(a) }
