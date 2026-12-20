import { bindings, defineConfig } from "cf/config";

export default defineConfig({
  worker: {
    name: "d1-blog-server",
    compatibilityDate: "2024-04-15",
    entrypoint: "./build/worker.mjs",
    env: { DB: bindings.d1({ name: "d1-blog-server" }) },
  },
});
