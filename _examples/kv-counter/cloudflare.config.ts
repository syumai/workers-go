import { bindings, defineConfig } from "cf/config";

export default defineConfig({
  worker: {
    name: "kv-counter",
    compatibilityDate: "2022-05-13",
    compatibilityFlags: ["streams_enable_constructors"],
    entrypoint: "./build/worker.mjs",
    env: { COUNTER: bindings.kv({}) },
  },
});
