# env

* This app returns a message set as `MY_ENV` in cloudflare.config.ts.

## Demo

* https://env.syumai.workers.dev/

## Development

### Requirements

* Node.js 24 and pnpm (run `pnpm -C .. install` once for [all examples](../README.md))
* Go 1.24.0 or later

### Commands

```
make dev     # run dev server
make build   # build Go Wasm binary
make deploy  # deploy worker
```
