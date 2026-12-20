import { bindings, defineConfig } from "cf/config";

export default defineConfig({
  worker: {
    name: "rpc-go",
    compatibilityDate: "2024-04-03",
    entrypoint: "./build/worker.mjs",
    env: {
      SELF: bindings.worker({
        worker: "rpc-go",
        exportName: "MyService",
      }),
    },
  },
});
