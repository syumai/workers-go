.PHONY: dev build
dev:
	pnpm exec cf dev

build:
	go run ../../cmd/workers-assets-gen -mode=go
	GOOS=js GOARCH=wasm go build -o ./build/app.wasm .
