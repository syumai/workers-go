# cron-job-template-go

- A template for starting a Cloudflare Worker project with a cron job using Go.
- This template uses the [workers](https://github.com/syumai/workers-go) package to schedule and run cron jobs.

## Notice

- A free plan Cloudflare Workers only accepts ~1MB sized workers.
  - Go Wasm binaries easily exceed this limit, so _you'll need to use a paid plan of Cloudflare Workers_ (which accepts ~5MB sized workers).
  - There's also a TinyGo version of this that can be found [here](https://github.com/syumai/workers-go/tree/main/_templates/cloudflare/cron-tinygo).

## Usage

- `main.go` includes a simple cron job implementation. Feel free to edit this code and implement your own cron job logic.

## Requirements

- Node.js 24 and npm
- Go 1.24.0 or later

## Getting Started

Choose a unique Worker name in `cloudflare.config.ts` before deploying.

- Create a new worker project using this template.

```console
npx degit syumai/workers-go/_templates/cloudflare/cron-go my-app
```

- Initialize a project.

```console
cd my-app
npm install
go mod init example.com/my-app
go mod tidy
npm start # start running dev server
```

## Development

### Commands

```
npm start      # run dev server
npm run build  # build Go Wasm binary
npm run deploy # deploy worker
```

### Testing the Dev Server

- To test the cron job, you can simulate the cron event by sending an HTTP request to the dev server.

```console
curl http://localhost:8787/__scheduled
```

- You should see the scheduled time printed in the console.
