.PHONY: dev
dev:
	pnpm exec cf dev

.PHONY: build
build:
	go run ../../cmd/workers-assets-gen -mode=go
	GOOS=js GOARCH=wasm go build -o ./build/app.wasm .

.PHONY: deploy
deploy:
	pnpm exec cf deploy

.PHONY: create-db
create-db:
	pnpm exec cf d1 create --name d1-blog-server

.PHONY: init-db
init-db:
	pnpm exec cf d1 raw "$(DB_ID)" --sql "$$(cat schema.sql)"

.PHONY: init-db-local
init-db-local:
	pnpm exec cf d1 raw DB --local --sql "$$(cat schema.sql)"
