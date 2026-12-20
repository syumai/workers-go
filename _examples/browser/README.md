# browser example

* This example demonstrates running a Go HTTP server within the browser.
  - It's just a static page.
* It showcases calculating the sum of two numbers, with the result rendered inside an iframe.

## Demo

* https://browser-example.syumai.workers.dev

## Requirements

- Node.js 24 and pnpm
- Go 1.24.0 or later

## Development

### Commands

```
pnpm -C .. install
pnpm run dev    # run dev server
pnpm run build  # build Go Wasm binary
pnpm run deploy # deploy static assets
```
