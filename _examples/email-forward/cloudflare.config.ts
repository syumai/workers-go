import { bindings, defineConfig } from "cf/config";

export default defineConfig({
  worker: {
    name: "email-forward",
    compatibilityDate: "2024-01-03",
    entrypoint: "./build/worker.mjs",
    env: {
      SEND_EMAIL: bindings.sendEmail({}),
    },
  },
});
