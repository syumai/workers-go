package sockets

import (
	"net"
	"sync"
)

// Listen returns the TCP listener for this Wasm instance. Use it with a
// server that accepts a net.Listener, such as http.Server.Serve. Register
// other handlers before the first Accept, which signals readiness to Workers.
//
// Each connect event delivers exactly one connection. Further Accept calls
// block until the connection or listener is closed, then return net.ErrClosed.
// Use either Listen or Handle for the TCP trigger.
func Listen() net.Listener {
	return defaultListener()
}

var defaultListener = sync.OnceValue(newListener)

type listener struct {
	ready   sync.Once
	mu      sync.Mutex
	changed *sync.Cond
	addr    net.Addr
	pending *Socket
	closed  bool
}

func newListener() *listener {
	l := &listener{}
	l.changed = sync.NewCond(&l.mu)
	registerHandler(l.serve)
	return l
}

func (l *listener) serve(conn *Socket) error {
	l.mu.Lock()
	if l.closed || l.addr != nil {
		l.mu.Unlock()
		return net.ErrClosed
	}
	l.addr = conn.LocalAddr()
	l.pending = conn
	l.changed.Signal()
	l.mu.Unlock()

	// Keep the connect promise alive while the server owns the connection.
	<-conn.ctx.Done()
	return l.Close()
}

func (l *listener) Accept() (net.Conn, error) {
	l.ready.Do(ready)
	l.mu.Lock()
	defer l.mu.Unlock()
	for l.pending == nil && !l.closed {
		l.changed.Wait()
	}
	if l.closed {
		return nil, net.ErrClosed
	}
	conn := l.pending
	l.pending = nil
	return conn, nil
}

func (l *listener) Close() error {
	l.mu.Lock()
	l.closed = true
	pending := l.pending
	l.pending = nil
	l.changed.Broadcast()
	l.mu.Unlock()
	// An accepted connection belongs to the server. Only close a socket
	// that arrived before Close but was never accepted.
	if pending != nil {
		return pending.Close()
	}
	return nil
}

func (l *listener) Addr() net.Addr {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.addr == nil {
		return tcpAddr("")
	}
	return l.addr
}
