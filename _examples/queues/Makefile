.PHONY: dev
dev:
	pnpm exec cf dev

.PHONY: build
build:
	go run ../../cmd/workers-assets-gen -mode=go
	GOOS=js GOARCH=wasm go build -o ./build/app.wasm ./...

.PHONY: create-queue
create-queue:
	pnpm exec cf queues create --queue-name my-queue

.PHONY: deploy
deploy:
	pnpm exec cf deploy
