import { defineConfig } from "cf/config";

export default defineConfig({
  worker: {
    name: "tail-worker",
    compatibilityDate: "2024-01-03",
    entrypoint: "./build/worker.mjs",
  },
});
