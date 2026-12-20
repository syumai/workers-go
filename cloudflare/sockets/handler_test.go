//go:build js && wasm

package sockets

import (
	"errors"
	"io"
	"net"
	"strings"
	"syscall/js"
	"testing"
	"time"

	"github.com/syumai/workers-go/internal/jsutil"
)

func TestHandleNonBlock(t *testing.T) {
	info := js.ValueOf(map[string]any{"localAddress": "worker:8788"})
	fs := newFakeSocket([][]byte{[]byte("he"), []byte("llo")}, jsutil.PromiseClass.Call("resolve", info))
	HandleNonBlock(func(c net.Conn) error {
		if c.LocalAddr().Network() != "tcp" || c.LocalAddr().String() != "worker:8788" || c.RemoteAddr().String() != "" {
			t.Errorf("unexpected addresses: %v, %v", c.LocalAddr(), c.RemoteAddr())
		}
		// HTTP/2 can clear deadlines as it takes ownership of a connection.
		c.SetDeadline(time.Now().Add(-time.Hour))
		c.SetDeadline(time.Time{})
		if _, err := io.Copy(c, c); err != nil {
			return err
		}
		return c.Close()
	})
	if _, err := jsutil.AwaitPromise(jsutil.Binding.Call("handleConnect", fs.val)); err != nil {
		t.Fatal(err)
	}
	if got := string(fs.writtenBytes()); got != "hello" || fs.closeCount != 1 {
		t.Fatalf("echo = %q, close count = %d", got, fs.closeCount)
	}
}

func TestHandleNonBlockError(t *testing.T) {
	fs := newFakeSocket(nil, js.Value{})
	HandleNonBlock(func(c net.Conn) error { return errors.New("tcp failed") })
	_, err := jsutil.AwaitPromise(jsutil.Binding.Call("handleConnect", fs.val))
	if err == nil || !strings.Contains(err.Error(), "tcp failed") || !fs.closeCalled() {
		t.Fatalf("error = %v, closed = %v", err, fs.closeCalled())
	}
}
