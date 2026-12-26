//go:build js && wasm

package main

import (
	"context"
	"errors"
	"io"
	"log"
	"net"
	"net/http"

	"connectrpc.com/connect"
	"github.com/syumai/workers-go"
	"github.com/syumai/workers-go/cloudflare/sockets"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

const (
	echoPath = "/example.v1.EchoService/Echo"
	chatPath = "/example.v1.EchoService/Chat"
)

func main() {
	mux := http.NewServeMux()
	mux.Handle(echoPath, connect.NewUnaryHandler(echoPath, echo))
	mux.Handle(chatPath, connect.NewBidiStreamHandler(chatPath, chat))
	// Only the health check is exposed through the HTTP fetch handler.
	http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "ok")
	})
	workers.ServeNonBlock(nil)

	// Accept signals readiness. Serve handles all RPCs on the connection
	// and returns net.ErrClosed when the client disconnects.
	var protocols http.Protocols
	protocols.SetUnencryptedHTTP2(true)
	server := http.Server{Handler: mux, Protocols: &protocols}
	if err := server.Serve(sockets.Listen()); err != nil && !errors.Is(err, net.ErrClosed) {
		log.Fatal(err)
	}
}

func echo(_ context.Context, req *connect.Request[wrapperspb.StringValue]) (*connect.Response[wrapperspb.StringValue], error) {
	if req.Peer().Protocol != connect.ProtocolGRPC {
		return nil, connect.NewError(connect.CodeUnimplemented, errors.New("native gRPC required"))
	}
	if req.Msg.Value == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("empty message"))
	}
	res := connect.NewResponse(req.Msg)
	res.Trailer().Set("X-Rpc-Protocol", req.Peer().Protocol)
	return res, nil
}

func chat(_ context.Context, stream *connect.BidiStream[wrapperspb.StringValue, wrapperspb.StringValue]) error {
	if stream.Peer().Protocol != connect.ProtocolGRPC {
		return connect.NewError(connect.CodeUnimplemented, errors.New("native gRPC required"))
	}
	for {
		msg, err := stream.Receive()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if err := stream.Send(msg); err != nil {
			return err
		}
	}
}
