# [Cron](https://developers.cloudflare.com/workers/platform/triggers/cron-triggers/)

* Create a worker to be triggered by Cron.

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

#### Testing cron schedule

* With curl command below, you can test the cron schedule.
  - see: https://developers.cloudflare.com/workers/runtime-apis/handlers/scheduled/#background

```
curl "http://localhost:8787/__scheduled?cron=*+*+*+*+*"
```
