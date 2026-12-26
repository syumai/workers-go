import { bindings, defineConfig, exports } from "cf/config";

const name = "my-app";

export default defineConfig({
  worker: {
    name,
    compatibilityDate: "2026-09-23",
    entrypoint: "./build/worker.mjs",
    env: {
      COUNTER: bindings.durableObject({
        worker: name,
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
