# basic-auth-proxy

* This is an example of an HTTP proxy server with Basic-Auth .
* This proxy server adds Basic-Auth to `https://syum.ai` .

## Demo

* https://basic-auth-proxy.syumai.workers.dev/
* Try:
  - userName: `user`
  - password: `password`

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
