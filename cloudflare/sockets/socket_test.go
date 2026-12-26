//go:build js && wasm

package sockets

import (
	"context"
	"errors"
	"io"
	"net"
	"os"
	"syscall/js"
	"testing"
	"time"
)

// These tests build *Socket directly (rather than via newSocket) so that
// each func field can be swapped out independently.

func TestSocket_Close_callsClose(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	pr, pw := io.Pipe()
	t.Cleanup(func() { pw.Close() })

	var closeCalled bool
	s := &Socket{
		ctx:    ctx,
		cancel: cancel,
		reader: pr,

		close: func() { closeCalled = true },
	}

	if err := s.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	if !closeCalled {
		t.Error("close func field was not called")
	}
	if ctx.Err() == nil {
		t.Error("ctx was not canceled after Close")
	}

	// Close cancels the Socket's context; a Read afterwards should fail
	// rather than block forever.
	if _, err := s.Read(make([]byte, 1)); !errors.Is(err, net.ErrClosed) {
		t.Errorf("Read() after Close error = %v, want errors.Is(_, net.ErrClosed)", err)
	}
}

func TestSocket_CloseRead(t *testing.T) {
	var called bool
	s := &Socket{closeRead: func() { called = true }}

	if err := s.CloseRead(); err != nil {
		t.Fatalf("CloseRead() error = %v", err)
	}
	if !called {
		t.Error("closeRead func field was not called")
	}
}

func TestSocket_CloseWrite(t *testing.T) {
	var called bool
	s := &Socket{closeWrite: func() { called = true }}

	if err := s.CloseWrite(); err != nil {
		t.Fatalf("CloseWrite() error = %v", err)
	}
	if !called {
		t.Error("closeWrite func field was not called")
	}
}

func TestSocket_SetDeadline_read(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	pr, pw := io.Pipe()
	t.Cleanup(func() { pw.Close() })

	s := &Socket{
		ctx:    ctx,
		cancel: cancel,
		reader: pr,
	}

	// Nothing is ever written to pw, so the only way Read can return is via
	// the deadline.
	if err := s.SetReadDeadline(time.Now().Add(-time.Hour)); err != nil {
		t.Fatalf("SetReadDeadline() error = %v", err)
	}
	if _, err := s.Read(make([]byte, 1)); !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Errorf("Read() error = %v, want errors.Is(_, os.ErrDeadlineExceeded)", err)
	}
}

func TestSocket_SetDeadline_write(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	// An already expired deadline must not submit a write to JS.
	s := &Socket{ctx: ctx, cancel: cancel}

	if err := s.SetWriteDeadline(time.Now().Add(-time.Hour)); err != nil {
		t.Fatalf("SetWriteDeadline() error = %v", err)
	}
	if _, err := s.Write([]byte("x")); !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Errorf("Write() error = %v, want errors.Is(_, os.ErrDeadlineExceeded)", err)
	}
}

// TestSocket_LocalAddr_RemoteAddr fixes the current behavior: neither
// address is available yet.
func TestSocket_LocalAddr_RemoteAddr(t *testing.T) {
	s := &Socket{}
	if got := s.LocalAddr(); got != nil {
		t.Errorf("LocalAddr() = %v, want nil", got)
	}
	if got := s.RemoteAddr(); got != nil {
		t.Errorf("RemoteAddr() = %v, want nil", got)
	}
}

func TestSocket_StartTLS(t *testing.T) {
	upgraded := newFakeSocket(nil, js.Value{})

	var startTLSCalled bool
	s := &Socket{
		ctx: context.Background(),
		startTLS: func() js.Value {
			startTLSCalled = true
			return upgraded.val
		},
	}

	got := s.StartTLS()
	if !startTLSCalled {
		t.Error("startTLS func field was not called")
	}
	if got == nil {
		t.Fatal("StartTLS() = nil")
	}
	if got == s {
		t.Error("StartTLS() returned the same *Socket instance")
	}
}

type blockedReader struct{ started, release chan struct{} }

func (r blockedReader) Read(p []byte) (int, error) {
	close(r.started)
	<-r.release
	return copy(p, "abc"), io.EOF
}

func TestPendingReadDeadline(t *testing.T) {
	r := blockedReader{make(chan struct{}), make(chan struct{})}
	s := &Socket{ctx: context.Background(), reader: r}
	b := []byte("old")
	done := make(chan error, 1)
	go func() { _, err := s.Read(b); done <- err }()
	<-r.started
	s.SetReadDeadline(time.Now().Add(time.Minute))
	s.SetReadDeadline(time.Time{})
	s.SetReadDeadline(time.Now().Add(-time.Second))
	select {
	case err := <-done:
		if !errors.Is(err, os.ErrDeadlineExceeded) {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("deadline failed to interrupt Read")
	}
	s.SetDeadline(time.Time{})
	close(r.release)
	got, err := io.ReadAll(io.LimitReader(s, 2))
	if err != nil || string(got) != "ab" {
		t.Fatalf("first bytes: %q, %v", got, err)
	}
	tail, err := io.ReadAll(s)
	if err != nil || string(tail) != "c" || string(b) != "old" {
		t.Fatalf("tail %q, err %v, reused buffer %q", tail, err, b)
	}
}

func TestPendingWriteDeadline(t *testing.T) {
	started := make(chan struct{})
	var resolve js.Value
	executor := js.FuncOf(func(_ js.Value, args []js.Value) any {
		resolve = args[0]
		return nil
	})
	defer executor.Release()
	promise := js.Global().Get("Promise").New(executor)
	write := js.FuncOf(func(_ js.Value, args []js.Value) any {
		close(started)
		return promise
	})
	defer write.Release()
	writer := js.Global().Get("Object").New()
	writer.Set("write", write)
	s := &Socket{ctx: context.Background(), writerVal: writer}
	done := make(chan error, 1)
	go func() { _, err := s.Write([]byte("abc")); done <- err }()
	<-started
	defer resolve.Invoke()
	s.SetWriteDeadline(time.Now().Add(time.Millisecond))
	select {
	case err := <-done:
		if !errors.Is(err, os.ErrDeadlineExceeded) {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("deadline failed to interrupt Write")
	}
}
