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

# Deploys onto a Cloudflare temporary account. Same credential requirement
# as `cf dev`: the AI binding is accepted there, and the embedding
# call runs against Workers AI.
.PHONY: deploy-temporary
deploy-temporary:
	pnpm exec cf deploy --temporary-account
