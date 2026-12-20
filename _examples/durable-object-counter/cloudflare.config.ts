import { bindings, defineConfig, exports } from "cf/config";

export default defineConfig({
  worker: {
    name: "durable-object-counter",
    compatibilityDate: "2022-05-13",
    compatibilityFlags: ["streams_enable_constructors"],
    entrypoint: "./worker.mjs",
    env: {
      COUNTER: bindings.durableObject({
        worker: "durable-object-counter",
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
