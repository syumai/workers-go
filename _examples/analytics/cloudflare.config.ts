import { bindings, defineConfig } from "cf/config";

export default defineConfig({
  worker: {
    name: "workers-go-analytics",
    compatibilityDate: "2025-06-01",
    entrypoint: "./build/worker.mjs",
    env: {
      ANALYTICS: bindings.analyticsEngineDataset({
        name: "workers_go_example",
      }),
    },
  },
});
