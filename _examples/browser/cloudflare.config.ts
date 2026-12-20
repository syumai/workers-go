import { defineConfig } from "cf/config";

export default defineConfig({
  worker: {
    name: "browser-example",
    compatibilityDate: "2025-04-08",
    assets: {
      htmlHandling: "drop-trailing-slash",
    },
  },
});
