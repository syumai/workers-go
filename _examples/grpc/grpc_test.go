//go:build e2e && !js

package main

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"testing"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

func TestGRPC(t *testing.T) {
	addr := os.Getenv("GRPC_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8788"
	}
	var protocols http.Protocols
	protocols.SetUnencryptedHTTP2(true)
	client := &http.Client{Transport: &http.Transport{Protocols: &protocols}}
	defer client.CloseIdleConnections()
	base := "http://" + addr + "/example.v1.EchoService/"
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	call := func(msg string, opts ...connect.ClientOption) (*connect.Response[wrapperspb.StringValue], error) {
		rpc := connect.NewClient[wrapperspb.StringValue, wrapperspb.StringValue](client, base+"Echo", opts...)
		return rpc.CallUnary(ctx, connect.NewRequest(wrapperspb.String(msg)))
	}
	res, err := call("hello", connect.WithGRPC())
	if err != nil {
		t.Fatal(err)
	}
	if res.Msg.Value != "hello" || res.Header().Get("Content-Type") != "application/grpc" ||
		res.Trailer().Get("Grpc-Status") != "0" || res.Trailer().Get("X-Rpc-Protocol") != connect.ProtocolGRPC {
		t.Fatalf("unexpected gRPC response: %q, headers %v, trailers %v", res.Msg.Value, res.Header(), res.Trailer())
	}
	if _, err := call("", connect.WithGRPC()); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("empty echo: %v, want invalid_argument", err)
	}
	// A successful call with either web protocol would give us a false positive.
	for _, opts := range [][]connect.ClientOption{nil, {connect.WithGRPCWeb()}} {
		if _, err := call("hello", opts...); connect.CodeOf(err) != connect.CodeUnimplemented {
			t.Fatalf("non-gRPC echo: %v, want unimplemented", err)
		}
	}

	chat := connect.NewClient[wrapperspb.StringValue, wrapperspb.StringValue](client, base+"Chat", connect.WithGRPC())
	stream := chat.CallBidiStream(ctx)
	defer stream.CloseResponse()
	// Receive each echo while the request stream is still open.
	for _, msg := range []string{"one", "two"} {
		if err := stream.Send(wrapperspb.String(msg)); err != nil {
			t.Fatal(err)
		}
		got, err := stream.Receive()
		if err != nil || got.Value != msg {
			t.Fatalf("receive: %v, %v, want %q", got, err, msg)
		}
	}
	if err := stream.CloseRequest(); err != nil {
		t.Fatal(err)
	}
	if _, err := stream.Receive(); !errors.Is(err, io.EOF) || stream.ResponseTrailer().Get("Grpc-Status") != "0" {
		t.Fatalf("stream end: %v, trailers %v", err, stream.ResponseTrailer())
	}
}
