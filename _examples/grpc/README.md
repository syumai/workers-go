# Native gRPC on a TCP Worker

This Worker runs a Connect-Go server inside Go Wasm. Each TCP connection
gets its own Wasm instance. `http.Server.Serve(sockets.Listen())` handles
multiple RPCs over that connection using Go's built-in HTTP/2 server.
The listener signals readiness on its first `Accept` and returns
`net.ErrClosed` after the connection closes.

Both methods in [echo.proto](echo.proto) check the protocol reported by
Connect-Go and reject Connect and gRPC-Web calls.

## Run locally

Use Go 1.25 or later, Node.js 24, pnpm and make. From this directory run

```sh
pnpm -C .. install
make dev
```

The Cloudflare CLI starts a plaintext HTTP/2 listener on TCP port 8788.
The separate HTTP development port only serves `/healthz`.

In another terminal, from this directory, use [grpcurl](https://github.com/fullstorydev/grpcurl).
The proto file supplies the service description without server reflection.

```sh
grpcurl -v -plaintext -proto echo.proto -d '"hello"' 127.0.0.1:8788 example.v1.EchoService/Echo
grpcurl -v -plaintext -proto echo.proto -d '"one" "two"' 127.0.0.1:8788 example.v1.EchoService/Chat
```

`Echo` returns `"hello"`, the content type `application/grpc` and a
`x-rpc-protocol: grpc` trailer. An empty string returns `InvalidArgument`.
`Chat` echoes each message as it arrives on a bidirectional stream.

Run `go test -tags e2e -count=1 .` against the running Worker to check
the protocol, status trailers and streaming. From the repository root,
`go test -tags e2e -run '^TestGRPC$' -count=1 ./e2e` builds and starts
its own Worker on a free port.

The TCP trigger configures a local listener. For public traffic, see
[Cloudflare's connect handler guide](https://developers.cloudflare.com/workers/runtime-apis/handlers/connect/).
This example expects plaintext HTTP/2 after TLS termination.
