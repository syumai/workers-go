import { defineConfig } from "cf/config";

export default defineConfig({
  worker: {
    name: "simple-json-server",
    compatibilityDate: "2022-05-13",
    compatibilityFlags: ["streams_enable_constructors"],
    entrypoint: "./build/worker.mjs",
  },
});
