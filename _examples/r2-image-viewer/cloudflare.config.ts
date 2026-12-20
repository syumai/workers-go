import { bindings, defineConfig } from "cf/config";

export default defineConfig(({ isPreview }) => ({
  worker: {
    name: "r2-image-viewer-tinygo",
    compatibilityDate: "2022-05-13",
    compatibilityFlags: ["streams_enable_constructors"],
    entrypoint: "./build/worker.mjs",
    env: {
      BUCKET: bindings.r2({
        name: isPreview ? "r2-image-viewer-dev" : "r2-image-viewer",
      }),
    },
  },
}));
