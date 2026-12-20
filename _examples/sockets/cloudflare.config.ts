import { defineConfig } from "cf/config";

export default defineConfig({
  worker: {
    name: "sockets",
    compatibilityDate: "2024-01-03",
    entrypoint: "./build/worker.mjs",
  },
});
