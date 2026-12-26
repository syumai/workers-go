# hello

* This app just returns a message `Hello, world!`.
* If a url param like `?name=syumai` given, then a message `Hello, syumai!` will be returned.

## Demo

* https://hello.syumai.workers.dev/
* https://hello.syumai.workers.dev/?name=syumai

## Development

### Requirements

* Node.js 24 and pnpm (run `pnpm -C .. install` once for [all examples](../README.md))
* Go

### Commands

```
make dev     # run dev server
make build   # build Go Wasm binary
make deploy # deploy worker
```
