import { bindings, defineConfig } from "cf/config";

export default defineConfig({
  worker: {
    name: "workers-go-ai",
    compatibilityDate: "2025-06-01",
    entrypoint: "./build/worker.mjs",
    env: {
      AI: bindings.ai({}),
    },
  },
});
