//go:build js && wasm

package r2

import (
	"io"

	"github.com/syumai/workers-go/exp/internal/jsrt"
)

// Body returns nil for the metadata-only result of a failed Get precondition.
// A successful Get of an empty object still returns a non-nil stream.
// See https://developers.cloudflare.com/r2/api/workers/workers-api-reference/.
func (x *R2ObjectBody) Body() io.ReadCloser {
	body := x.v.Get("body")
	if jsrt.IsNil(body) {
		return nil
	}
	return jsrt.ReadCloser(body)
}

// BodyUsed reports whether the body has been consumed. It is false when
// a failed precondition left the result without a body.
func (x *R2ObjectBody) BodyUsed() bool {
	used := x.v.Get("bodyUsed")
	return !jsrt.IsNil(used) && used.Bool()
}
