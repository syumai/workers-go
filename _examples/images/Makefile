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

# Deploys onto a Cloudflare temporary account. QA confirmed that account
# accepts the Images binding and that Info works on a small PNG.
.PHONY: deploy-temporary
deploy-temporary:
	pnpm exec cf deploy --temporary-account
