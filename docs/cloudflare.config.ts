import { defineConfig } from "cf/config";

export default defineConfig({
  worker: {
    name: "workers-go-docs",
    compatibilityDate: "2026-09-23",
    workersDev: false,
    previewUrls: true,
    domains: [
      "workers-go.syumai.dev",
    ],
  },
});
