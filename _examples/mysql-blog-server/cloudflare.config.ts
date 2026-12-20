import { defineConfig } from "cf/config";

export default defineConfig({
  worker: {
    name: "mysql-blog-server",
    compatibilityDate: "2024-01-03",
    entrypoint: "./build/worker.mjs",
  },
});
