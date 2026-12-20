module github.com/syumai/workers-go/_examples/grpc

go 1.25.0

require (
	connectrpc.com/connect v1.20.0
	github.com/syumai/workers-go v0.0.0
	google.golang.org/protobuf v1.36.11
)

replace github.com/syumai/workers-go => ../..
