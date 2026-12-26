import { bindings, defineConfig, exports } from "cf/config";

export default defineConfig({
  worker: {
    name: "durable-object-websocket",
    compatibilityDate: "2024-04-01",
    entrypoint: "./build/worker.mjs",
    env: {
      ROOM: bindings.durableObject({
        worker: "durable-object-websocket",
        exportName: "Room",
      }),
    },
    exports: {
      Room: exports.durableObject({
        storage: "sqlite",
      }),
    },
  },
});
