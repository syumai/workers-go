import { bindings, defineConfig } from "cf/config";

export default defineConfig({
  worker: {
    name: "workers-go-images",
    compatibilityDate: "2025-06-01",
    entrypoint: "./build/worker.mjs",
    env: {
      IMAGES: bindings.images({}),
    },
  },
});
