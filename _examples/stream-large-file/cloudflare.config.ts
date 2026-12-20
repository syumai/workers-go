import { defineConfig } from "cf/config";

export default defineConfig({
  worker: {
    name: "stream-large-file",
    compatibilityDate: "2023-12-01",
    entrypoint: "./build/worker.mjs",
  },
});
