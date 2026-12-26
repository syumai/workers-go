# kv-counter

* This app counts page view using Cloudflare KV.

## Demo

* https://kv-counter.syumai.workers.dev/

## Development

### Requirements

* Node.js 24 and pnpm (run `pnpm -C .. install` once for [all examples](../README.md))
* Go 1.24.0 or later

### Commands

```
make dev                  # run dev server
make build                # build Go Wasm binary
make create-kv-namespace  # creates a kv namespace - set the returned id in bindings.kv in cloudflare.config.ts before deploy
make deploy               # deploy worker
```
