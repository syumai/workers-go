# tail-worker

An example of a [Tail Worker](https://developers.cloudflare.com/workers/observability/logs/tail-workers/)
that receives batches of trace events from another ("producer") Worker and
logs a summary of each, using
[`exp/cloudflare/tail`](https://github.com/syumai/workers-go/tree/main/exp/cloudflare/tail).

## Development

### Requirements

* Node.js 24 and pnpm (run `pnpm -C .. install` once for [all examples](../README.md))
* Go 1.21 or later

### Setup

1. Deploy this Worker (`make deploy`).
2. In the *producer* Worker you want to observe, set
   `worker.tailConsumers` in `cloudflare.config.ts`.
   ```ts
   tailConsumers: [{ worker: "tail-worker" }],
   ```
3. Deploy the producer Worker. Every invocation it handles now also
   delivers a batch of `TraceItem`s to this Worker's `tail(events, env,
   ctx)` handler.

### Commands

```
make dev    # run dev server
make build  # build Go Wasm binary
make deploy # deploy worker
```
