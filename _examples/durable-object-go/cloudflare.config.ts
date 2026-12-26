import { bindings, defineConfig, exports } from "cf/config";

export default defineConfig({
  worker: {
    name: "durable-object-go",
    compatibilityDate: "2024-04-01",
    entrypoint: "./build/worker.mjs",
    env: {
      COUNTER: bindings.durableObject({
        worker: "durable-object-go",
        exportName: "Counter",
      }),
    },
    exports: {
      Counter: exports.durableObject({
        storage: "sqlite",
      }),
    },
  },
});
