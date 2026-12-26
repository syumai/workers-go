package jsutil

import (
	"bytes"
	"fmt"
	"io"
	"syscall/js"
)

type RawJSBodyWriter interface {
	WriteRawJSBody(body js.Value)
}

type RawJSBodyGetter interface {
	GetRawJSBody() js.Value
}

// readableStreamToReadCloser implements io.Reader sourced from ReadableStreamDefaultReader.
//   - ReadableStreamDefaultReader: https://developer.mozilla.org/en-US/docs/Web/API/ReadableStreamDefaultReader
//   - This implementation is based on: https://deno.land/std@0.139.0/streams/conversion.ts#L76
type readableStreamToReadCloser struct {
	buf          bytes.Reader
	stream       js.Value
	streamReader *js.Value
}

var (
	_ io.ReadCloser   = (*readableStreamToReadCloser)(nil)
	_ io.WriterTo     = (*readableStreamToReadCloser)(nil)
	_ RawJSBodyGetter = (*readableStreamToReadCloser)(nil)
)

// Read reads bytes from ReadableStreamDefaultReader.
func (sr *readableStreamToReadCloser) Read(p []byte) (n int, err error) {
	if sr.streamReader == nil {
		r := sr.stream.Call("getReader")
		sr.streamReader = &r
	}
	// Keep pulling chunks until the buffer has data. Some chunks may be
	// empty (e.g. the priming chunk enqueued by readerToReadableStream.Pull
	// on its first call); an empty chunk must not be treated as EOF, which
	// is what bytes.Reader.Read would return if we fell through with an
	// empty buffer.
	for sr.buf.Len() == 0 {
		result, err := AwaitPromise(sr.streamReader.Call("read"))
		if err != nil {
			return 0, fmt.Errorf("JavaScript error on read: %w", err)
		}
		if result.Get("done").Bool() {
			return 0, io.EOF
		}
		chunk := result.Get("value")
		b := make([]byte, chunk.Get("byteLength").Int())
		js.CopyBytesToGo(b, chunk)
		sr.buf.Reset(b)
	}
	return sr.buf.Read(p)
}

func (sr *readableStreamToReadCloser) Close() error {
	if sr.streamReader == nil {
		return nil
	}
	sr.streamReader.Call("cancel")
	return nil
}

// readerWrapper is wrapper to disable readableStreamToReadCloser's WriteTo method.
type readerWrapper struct {
	io.Reader
}

func (sr *readableStreamToReadCloser) WriteTo(w io.Writer) (n int64, err error) {
	if w, ok := w.(RawJSBodyWriter); ok {
		w.WriteRawJSBody(sr.stream)
		return 0, nil
	}
	return io.Copy(w, &readerWrapper{sr})
}

func (sr *readableStreamToReadCloser) GetRawJSBody() js.Value {
	return sr.stream
}

// ConvertReadableStreamToReadCloser converts ReadableStream to io.ReadCloser.
func ConvertReadableStreamToReadCloser(stream js.Value) io.ReadCloser {
	return &readableStreamToReadCloser{
		stream: stream,
	}
}

// readerToReadableStream implements ReadableStream sourced from io.Reader.
//   - ReadableStream: https://developer.mozilla.org/docs/Web/API/ReadableStream
//   - This implementation is based on: https://deno.land/std@0.139.0/streams/conversion.ts#L230
type readerToReadableStream struct {
	initialized bool
	reader      io.Reader
	chunkBuf    []byte
}

// Pull implements ReadableStream's pull method.
//   - https://developer.mozilla.org/en-US/docs/Web/API/ReadableStream/ReadableStream#pull
func (rs *readerToReadableStream) Pull(controller js.Value) error {
	if !rs.initialized {
		ua := NewUint8Array(0)
		controller.Call("enqueue", ua)
		rs.initialized = true
		return nil
	}
	n, err := rs.reader.Read(rs.chunkBuf)
	if n != 0 {
		ua := NewUint8Array(n)
		js.CopyBytesToJS(ua, rs.chunkBuf[:n])
		controller.Call("enqueue", ua)
	}
	// Cloudflare Workers sometimes call `pull` to closed ReadableStream.
	// When the call happens, `io.ErrClosedPipe` should be ignored.
	if err == io.EOF || err == io.ErrClosedPipe {
		controller.Call("close")
		if err := rs.closeReader(); err != nil {
			return err
		}
		return nil
	}
	if err != nil {
		controller.Call("error", Error(err.Error()))
		if err := rs.closeReader(); err != nil {
			return err
		}
		return err
	}
	return nil
}

// Cancel implements ReadableStream's cancel method.
//   - https://developer.mozilla.org/en-US/docs/Web/API/ReadableStream/ReadableStream#cancel
func (rs *readerToReadableStream) Cancel() error {
	return rs.closeReader()
}

// closeReader closes the underlying reader if it implements io.Closer; a
// plain io.Reader has nothing to close.
func (rs *readerToReadableStream) closeReader() error {
	if c, ok := rs.reader.(io.Closer); ok {
		return c.Close()
	}
	return nil
}

// https://deno.land/std@0.139.0/streams/conversion.ts#L5
const defaultChunkSize = 16_640

// ConvertReaderToReadableStream converts an io.Reader to a ReadableStream. If
// reader also implements io.Closer (e.g. an io.ReadCloser), it is closed when
// the stream is closed or canceled.
func ConvertReaderToReadableStream(reader io.Reader) js.Value {
	stream := &readerToReadableStream{
		reader:   reader,
		chunkBuf: make([]byte, defaultChunkSize),
	}
	rsInit := NewObject()
	rsInit.Set("pull", js.FuncOf(func(_ js.Value, args []js.Value) any {
		var cb js.Func
		cb = js.FuncOf(func(this js.Value, pArgs []js.Value) any {
			defer cb.Release()
			resolve := pArgs[0]
			reject := pArgs[1]
			controller := args[0]
			go func() {
				// A panic that escapes stream.Pull must not be allowed to
				// propagate out of this goroutine: an unrecovered panic
				// terminates the whole wasm program without ever calling
				// resolve/reject, leaving the JS side's Promise pending
				// forever instead of surfacing the failure. Converting it
				// into a rejection keeps the Promise contract intact and
				// lets the JS caller observe the error.
				defer func() {
					if r := recover(); r != nil {
						reject.Invoke(Errorf("panic in ReadableStream pull: %v", r))
					}
				}()
				err := stream.Pull(controller)
				if err != nil {
					reject.Invoke(Error(err.Error()))
					return
				}
				resolve.Invoke()
			}()
			return js.Undefined()
		})
		return NewPromise(cb)
	}))
	rsInit.Set("cancel", js.FuncOf(func(js.Value, []js.Value) any {
		var cb js.Func
		cb = js.FuncOf(func(this js.Value, pArgs []js.Value) any {
			defer cb.Release()
			resolve := pArgs[0]
			reject := pArgs[1]
			go func() {
				// See the matching comment in pull's executor above: without
				// this, a panic in stream.Cancel would crash the wasm
				// program instead of rejecting the Promise.
				defer func() {
					if r := recover(); r != nil {
						reject.Invoke(Errorf("panic in ReadableStream cancel: %v", r))
					}
				}()
				err := stream.Cancel()
				if err != nil {
					reject.Invoke(Error(err.Error()))
					return
				}
				resolve.Invoke()
			}()
			return js.Undefined()
		})
		return NewPromise(cb)
	}))
	return ReadableStreamClass.New(rsInit)
}

// ConvertReaderToFixedLengthStream converts io.ReadCloser to TransformStream.
func ConvertReaderToFixedLengthStream(rc io.ReadCloser, size int64) js.Value {
	stream := MaybeFixedLengthStreamClass.New(js.ValueOf(size))
	go func(writer js.Value) {
		defer rc.Close()

		chunk := make([]byte, min(size, defaultChunkSize))
		AwaitPromise(writer.Get("ready"))
		for {
			n, err := rc.Read(chunk)
			if n > 0 {
				b := Uint8ArrayClass.New(n)
				js.CopyBytesToJS(b, chunk[:n])
				writer.Call("write", b)
			}
			if err != nil {
				AwaitPromise(writer.Get("ready"))
				writer.Call("close")
				return
			}
		}
	}(stream.Get("writable").Call("getWriter"))
	return stream.Get("readable")
}

// writableStreamToWriteCloser implements io.WriteCloser sourced from a
// WritableStreamDefaultWriter.
//   - WritableStreamDefaultWriter: https://developer.mozilla.org/docs/Web/API/WritableStreamDefaultWriter
type writableStreamToWriteCloser struct {
	writer js.Value
}

var _ io.WriteCloser = (*writableStreamToWriteCloser)(nil)

// Write copies p into a new Uint8Array and awaits the writer's write() call.
func (w *writableStreamToWriteCloser) Write(p []byte) (n int, err error) {
	ua := NewUint8Array(len(p))
	js.CopyBytesToJS(ua, p)
	if _, err := AwaitPromise(w.writer.Call("write", ua)); err != nil {
		return 0, err
	}
	return len(p), nil
}

// Close awaits the writer's close() call, then releases its lock on the
// stream.
func (w *writableStreamToWriteCloser) Close() error {
	_, err := AwaitPromise(w.writer.Call("close"))
	w.writer.Call("releaseLock")
	return err
}

// ConvertWritableStreamToWriteCloser converts a JS WritableStream to an
// io.WriteCloser, via getWriter(): Write awaits write(Uint8Array), and Close
// awaits close() before releasing the writer's lock.
func ConvertWritableStreamToWriteCloser(stream js.Value) io.WriteCloser {
	return &writableStreamToWriteCloser{writer: stream.Call("getWriter")}
}
