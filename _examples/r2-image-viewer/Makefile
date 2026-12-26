.PHONY: dev
dev:
	pnpm exec cf dev

.PHONY: build
build:
	go run ../../cmd/workers-assets-gen -mode=go
	GOOS=js GOARCH=wasm go build -o ./build/app.wasm ./...

.PHONY: create-bucket
create-bucket:
	pnpm exec cf r2 buckets create --name r2-image-viewer

.PHONY: deploy
deploy:
	pnpm exec cf deploy
