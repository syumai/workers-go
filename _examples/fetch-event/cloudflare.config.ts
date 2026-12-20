import { defineConfig } from "cf/config";

export default defineConfig({
  worker: {
    name: "fetch-event",
    compatibilityDate: "2023-02-24",
    entrypoint: "./build/worker.mjs",
  },
});
