import { defineConfig } from "cf/config";

export default defineConfig({
  worker: {
    name: "my-app",
    compatibilityDate: "2026-09-23",
    assets: {
      htmlHandling: "drop-trailing-slash",
    },
  },
});
