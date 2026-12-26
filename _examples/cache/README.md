# [Cache](https://developers.cloudflare.com/workers/runtime-apis/cache/)

The Cache API allows fine grained control of reading and writing from the Cloudflare global network.

### Development

#### Requirements

* Node.js 24 and pnpm (run `pnpm -C .. install` once for [all examples](../README.md))
* Go 1.24.0 or later

#### Commands

```
make dev     # run dev server
make build   # build Go Wasm binary
make deploy  # deploy worker
```