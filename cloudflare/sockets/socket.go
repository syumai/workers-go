package sockets

import (
	"context"
	"io"
	"net"
	"os"
	"sync"
	"syscall/js"
	"time"

	"github.com/syumai/workers-go/internal/jsutil"
)

func newSocket(ctx context.Context, sockVal js.Value, readDeadline, writeDeadline time.Time) *Socket {
	ctx, cancel := context.WithCancel(ctx)
	writerVal := sockVal.Get("writable").Call("getWriter")
	readerVal := sockVal.Get("readable")
	readCloser := jsutil.ConvertReadableStreamToReadCloser(readerVal)
	s := &Socket{
		ctx:    ctx,
		cancel: cancel,

		reader:    readCloser,
		writerVal: writerVal,

		startTLS:   func() js.Value { return sockVal.Call("startTls") },
		close:      func() { sockVal.Call("close") },
		closeRead:  func() { readCloser.Close() },
		closeWrite: func() { writerVal.Call("close") },
	}
	s.SetReadDeadline(readDeadline)
	s.SetWriteDeadline(writeDeadline)
	return s
}

type Socket struct {
	ctx    context.Context
	cancel context.CancelFunc

	localAddr, remoteAddr net.Addr
	closeOnce             sync.Once

	reader    io.Reader
	writerVal js.Value

	readDeadline, writeDeadline deadline
	readMu                      sync.Mutex
	pending                     *socketRead

	startTLS   func() js.Value
	close      func()
	closeRead  func()
	closeWrite func()
}

var _ net.Conn = (*Socket)(nil)

type socketRead struct {
	data []byte
	err  error
	done chan struct{}
}

// Read preserves an outstanding stream read across a timeout. The underlying
// JS promise cannot be cancelled without shutting down the readable stream.
func (t *Socket) Read(b []byte) (int, error) {
	t.readMu.Lock()
	defer t.readMu.Unlock()
	timeout := t.readDeadline.wait()
	select {
	case <-t.ctx.Done():
		return 0, net.ErrClosed
	case <-timeout:
		return 0, os.ErrDeadlineExceeded
	default:
	}
	if len(b) == 0 {
		return 0, nil
	}
	r := t.pending
	if r == nil {
		r = &socketRead{data: make([]byte, len(b)), done: make(chan struct{})}
		t.pending = r
		go func() {
			n, err := t.reader.Read(r.data)
			r.data, r.err = r.data[:n], err
			close(r.done)
		}()
	}
	select {
	case <-r.done:
		n := copy(b, r.data)
		r.data = r.data[n:]
		if len(r.data) > 0 {
			return n, nil
		}
		t.pending = nil
		return n, r.err
	case <-t.ctx.Done():
		return 0, net.ErrClosed
	case <-timeout:
		return 0, os.ErrDeadlineExceeded
	}
}

// Write copies b before starting asynchronous I/O so callers can reuse b
// as soon as Write returns, including after a deadline.
func (t *Socket) Write(b []byte) (int, error) {
	timeout := t.writeDeadline.wait()
	select {
	case <-t.ctx.Done():
		return 0, net.ErrClosed
	case <-timeout:
		return 0, os.ErrDeadlineExceeded
	default:
	}
	arr := jsutil.NewUint8Array(len(b))
	js.CopyBytesToJS(arr, b)
	promise := t.writerVal.Call("write", arr)
	done := make(chan error, 1)
	go func() {
		_, err := jsutil.AwaitPromise(promise)
		done <- err
	}()
	select {
	case err := <-done:
		if err != nil {
			return 0, err
		}
		return len(b), nil
	case <-t.ctx.Done():
		return 0, net.ErrClosed
	case <-timeout:
		return 0, os.ErrDeadlineExceeded
	}
}

// StartTLS upgrades an insecure socket to a secure one that uses TLS, returning a new *Socket.

func (t *Socket) StartTLS() *Socket {
	return newSocket(t.ctx, t.startTLS(), t.readDeadline.value(), t.writeDeadline.value())
}

// Close closes the connection.
// Any blocked Read or Write operations will be unblocked and return errors.
func (t *Socket) Close() error {
	t.closeOnce.Do(func() {
		t.cancel()
		t.SetDeadline(time.Time{})
		t.close()
	})
	return nil
}

// CloseRead closes the read side of the connection.
func (t *Socket) CloseRead() error {
	t.closeRead()
	return nil
}

// CloseWrite closes the write side of the connection.
func (t *Socket) CloseWrite() error {
	t.closeWrite()
	return nil
}

// LocalAddr returns the local network address, if known.
func (t *Socket) LocalAddr() net.Addr {
	return t.localAddr
}

// RemoteAddr returns the remote network address, if known.
func (t *Socket) RemoteAddr() net.Addr {
	return t.remoteAddr
}

// SetDeadline sets the read and write deadlines associated
// with the connection. It is equivalent to calling both
// SetReadDeadline and SetWriteDeadline.
//
// A deadline is an absolute time after which I/O operations
// fail instead of blocking. The deadline applies to all future
// and pending I/O, not just the immediately following call to
// Read or Write. After a deadline has been exceeded, the
// connection can be refreshed by setting a deadline in the future.
//
// If the deadline is exceeded a call to Read or Write or to other
// I/O methods will return an error that wraps os.ErrDeadlineExceeded.
// This can be tested using errors.Is(err, os.ErrDeadlineExceeded).
// The error's Timeout method will return true, but note that there
// are other possible errors for which the Timeout method will
// return true even if the deadline has not been exceeded.
//
// An idle timeout can be implemented by repeatedly extending
// the deadline after successful Read or Write calls.
//
// A zero value for t means I/O operations will not time out.
func (t *Socket) SetDeadline(deadline time.Time) error {
	t.SetReadDeadline(deadline)
	t.SetWriteDeadline(deadline)
	return nil
}

// SetReadDeadline sets the deadline for future Read calls
// and any currently-blocked Read call.
// A zero value for t means Read will not time out.
func (t *Socket) SetReadDeadline(deadline time.Time) error {
	t.readDeadline.set(deadline)
	return nil
}

// SetWriteDeadline sets the deadline for future Write calls
// and any currently-blocked Write call.
// Even if write times out, it may return n > 0, indicating that
// some of the data was successfully written.
// A zero value for t means Write will not time out.
func (t *Socket) SetWriteDeadline(deadline time.Time) error {
	t.writeDeadline.set(deadline)
	return nil
}
