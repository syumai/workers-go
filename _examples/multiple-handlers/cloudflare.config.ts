import { defineConfig, triggers } from "cf/config";

export default defineConfig({
  worker: {
    name: "multiple-handlers",
    compatibilityDate: "2023-02-24",
    entrypoint: "./build/worker.mjs",
    triggers: [
      triggers.scheduled({
        schedule: "* * * * *",
      }),
    ],
  },
});
