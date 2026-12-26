# worker-template-go

- A template for starting a Cloudflare Worker project with Go.
- This template uses [`workers-go`](https://github.com/syumai/workers-go) package to run an HTTP server.

## Notice

- If you want a smaller Wasm binary, you can use the [TinyGo template](https://github.com/syumai/workers-go/tree/main/_templates/cloudflare/worker-tinygo) instead.

## Usage

- `main.go` includes simple HTTP server implementation. Feel free to edit this code and implement your own HTTP server.

## Requirements

- Node.js 24 and npm
- Go 1.24.0 or later

## Getting Started

Choose a unique Worker name in `cloudflare.config.ts` before deploying.

- Create a new worker project using this template.

```console
npx degit syumai/workers-go/_templates/cloudflare/worker-go my-app
```

- Initialize a project.

```console
cd my-app
npm install
go mod init example.com/my-app
go mod tidy
npm start # start running dev server
curl http://localhost:8787/hello # outputs "Hello!"
```

## Development

### Commands

```
npm start      # run dev server
# or
go run .       # run dev server without cf (Cloudflare-related features are not available)
npm run build  # build Go Wasm binary
npm run deploy # deploy worker
```

### Testing dev server

- Just send HTTP request using some tools like curl.

```
$ curl http://localhost:8787/hello
Hello!
```

```
$ curl -X POST -d "test message" http://localhost:8787/echo
test message
```
