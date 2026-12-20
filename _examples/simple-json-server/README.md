# simple-json-server

* A simple HTTP JSON server implemented in Go and compiled with tinygo.

## Example

* https://simple-json-server.syumai.workers.dev

### Request

```
curl --location --request POST 'https://simple-json-server.syumai.workers.dev/hello' \
--header 'Content-Type: application/json' \
--data-raw '{
    "name": "syumai"
}'
```

### Response

```json
{
    "message": "Hello, syumai!"
}
```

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
