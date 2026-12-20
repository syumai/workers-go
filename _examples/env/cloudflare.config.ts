import { bindings, defineConfig } from "cf/config";

export default defineConfig({
  worker: {
    name: "env",
    compatibilityDate: "2022-05-13",
    compatibilityFlags: ["streams_enable_constructors"],
    entrypoint: "./build/worker.mjs",
    env: {
      MY_ENV: bindings.text("my env value"),
    },
  },
});
