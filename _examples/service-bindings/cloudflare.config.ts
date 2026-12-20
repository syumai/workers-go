import { bindings, defineConfig } from "cf/config";

export default defineConfig({
  worker: {
    name: "service-bindings",
    compatibilityDate: "2023-02-24",
    entrypoint: "./build/worker.mjs",
    env: {
      hello: bindings.worker({
        worker: "hello",
      }),
    },
  },
});
