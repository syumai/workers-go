.PHONY: dev
dev:
	pnpm exec cf dev

.PHONY: build
build:
	go run ../../cmd/workers-assets-gen -mode=go
	GOOS=js GOARCH=wasm go build -o ./build/app.wasm ./...

.PHONY: create-kv-namespace
create-kv-namespace:
	pnpm exec cf kv namespaces create --title COUNTER

.PHONY: deploy
deploy:
	pnpm exec cf deploy
