//go:build js && wasm

package sockets

import (
	"errors"
	"net"
	"syscall/js"
	"testing"

	"github.com/syumai/workers-go/internal/jstest"
	"github.com/syumai/workers-go/internal/jsutil"
)

func TestListener(t *testing.T) {
	before := jstest.ReadyCount(t)
	l := newListener()
	defer l.Close()
	if addr := l.Addr(); addr.Network() != "tcp" || addr.String() != "" {
		t.Fatalf("unexpected initial address: %v", addr)
	}
	info := js.ValueOf(map[string]any{
		"localAddress":  "127.0.0.1:8788",
		"remoteAddress": "[::1]:12345",
	})
	fs := newFakeSocket(nil, jsutil.PromiseClass.Call("resolve", info))
	promise := jsutil.Binding.Call("handleConnect", fs.val)
	conn, err := l.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, ok := conn.LocalAddr().(*net.TCPAddr); !ok || l.Addr() != conn.LocalAddr() || l.Addr().String() != "127.0.0.1:8788" {
		t.Errorf("local address: %v, listener: %v", conn.LocalAddr(), l.Addr())
	}
	if _, ok := conn.RemoteAddr().(*net.TCPAddr); !ok || conn.RemoteAddr().String() != "[::1]:12345" {
		t.Errorf("remote address: %v", conn.RemoteAddr())
	}
	// A second delivery must not replace the active connection.
	assertRejected(t)
	if fs.closeCalled() {
		t.Fatal("accepted socket closed prematurely")
	}
	next := make(chan error, 1)
	go func() {
		_, err := l.Accept()
		next <- err
	}()
	conn.Close()
	if _, err := jsutil.AwaitPromise(promise); err != nil {
		t.Fatal(err)
	}
	if err := <-next; !errors.Is(err, net.ErrClosed) {
		t.Fatalf("second Accept: %v", err)
	}
	if fs.closeCount != 1 || jstest.ReadyCount(t)-before != 1 {
		t.Fatalf("close count = %d, ready count = %d", fs.closeCount, jstest.ReadyCount(t)-before)
	}
}

func assertRejected(t *testing.T) {
	t.Helper()
	fs := newFakeSocket(nil, js.Value{})
	_, err := jsutil.AwaitPromise(jsutil.Binding.Call("handleConnect", fs.val))
	if err == nil || fs.closeCount != 1 {
		t.Fatalf("unexpected delivery: err = %v, close count = %d", err, fs.closeCount)
	}
}

func TestListenerClose(t *testing.T) {
	t.Run("before delivery", func(t *testing.T) {
		l := newListener()
		l.Close()
		assertRejected(t)
		if _, err := l.Accept(); !errors.Is(err, net.ErrClosed) {
			t.Fatalf("Accept after Close: %v", err)
		}
	})
	t.Run("pending", func(t *testing.T) {
		l := newListener()
		fs := newFakeSocket(nil, js.Value{})
		promise := jsutil.Binding.Call("handleConnect", fs.val)
		l.mu.Lock()
		for l.pending == nil {
			l.changed.Wait()
		}
		l.mu.Unlock()
		l.Close()
		if _, err := jsutil.AwaitPromise(promise); err != nil || fs.closeCount != 1 {
			t.Fatalf("pending socket: err = %v, close count = %d", err, fs.closeCount)
		}
		if _, err := l.Accept(); !errors.Is(err, net.ErrClosed) {
			t.Fatalf("Accept after Close: %v", err)
		}
	})
	t.Run("accepted", func(t *testing.T) {
		l := newListener()
		fs := newFakeSocket(nil, js.Value{})
		promise := jsutil.Binding.Call("handleConnect", fs.val)
		conn, err := l.Accept()
		if err != nil {
			t.Fatal(err)
		}
		l.Close()
		if fs.closeCalled() {
			t.Fatal("listener closed an accepted connection")
		}
		conn.Close()
		if _, err := jsutil.AwaitPromise(promise); err != nil || fs.closeCount != 1 {
			t.Fatalf("accepted socket: err = %v, close count = %d", err, fs.closeCount)
		}
	})
}
