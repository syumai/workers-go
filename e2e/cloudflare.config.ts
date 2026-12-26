import { bindings, defineConfig, exports, triggers } from "cf/config";

// Each cf dev process serves just the fixture selected by --mode. TestMain
// builds the Wasm and JS ahead of time so the fixtures share one toolchain.
export default defineConfig(({ mode = "kitchensink" }) => {
  const fixture = mode === "ai" ? "kitchensink" : mode;
  const worker = {
    name: mode,
    compatibilityDate: "2025-06-01",
    entrypoint: `./testdata/workers/${fixture}/build/worker.mjs`,
  };

  switch (mode) {
    case "kitchensink":
      return {
        worker: {
          ...worker,
          triggers: [
            triggers.scheduled({ schedule: "* * * * *" }),
            triggers.queue({ name: "kitchensink-queue", maxBatchSize: 1, maxBatchTimeout: 1 }),
          ],
          env: {
            GREETING: bindings.text("hello"),
            KV: bindings.kv({ id: "kitchensink-kv" }),
            R2: bindings.r2({ name: "kitchensink-r2" }),
            DB: bindings.d1({ name: "kitchensink", id: "kitchensink-db" }),
            QUEUE: bindings.queue({ name: "kitchensink-queue" }),
            CF_VERSION_METADATA: bindings.versionMetadata(),
            RATE_LIMITER: bindings.rateLimit({ namespace: "1001", simple: { limit: 2, period: 10 } }),
            // workerd accepts writes and discards the points.
            ANALYTICS: bindings.analyticsEngineDataset({ name: "kitchensink" }),
            IMAGES: bindings.images({}),
          },
        },
      };
    case "ai":
      // This binding requires a remote proxy, so keep it out of local tests.
      return { worker: { ...worker, name: "kitchensink-ai", env: { AI: bindings.ai({}) } } };
    case "durableobject":
      return {
        worker: {
          ...worker,
          entrypoint: "./testdata/workers/durableobject/entry.mjs",
          env: {
            COUNTER: bindings.durableObject({ worker: mode, exportName: "Counter" }),
            NOTEBOOK: bindings.durableObject({ worker: mode, exportName: "Notebook" }),
          },
          exports: {
            Counter: exports.durableObject({ storage: "sqlite" }),
            Notebook: exports.durableObject({ storage: "sqlite" }),
          },
        },
      };
    case "workflow":
      return {
        worker: {
          ...worker,
          env: {
            E2E_WORKFLOW: bindings.workflow({ worker: mode, name: "e2e-workflow", exportName: "E2EWorkflow" }),
          },
          exports: { E2EWorkflow: exports.workflow({ name: "e2e-workflow" }) },
        },
      };
    case "websocket":
      // Enforce manual close even if a future compatibility date enables auto-reply.
      return { worker: { ...worker, compatibilityFlags: ["web_socket_manual_reply_to_close"] } };
    case "tinygo":
      return { worker: { ...worker, env: { KV: bindings.kv({ id: "tinygo-kv" }) } } };
    case "grpc":
      return {
        worker: {
          ...worker,
          compatibilityDate: "2026-12-16",
          entrypoint: "../_examples/grpc/build/worker.mjs",
          triggers: [triggers.connect({ protocol: "tcp", port: Number(process.env.GRPC_PORT) })],
        },
      };
    case "sockets":
      return { worker };
    default:
      throw new Error(`Unknown fixture: ${mode}`);
  }
});
