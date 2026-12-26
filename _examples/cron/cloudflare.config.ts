import { defineConfig, triggers } from "cf/config";

export default defineConfig({
  worker: {
    name: "scheduled",
    compatibilityDate: "2023-02-24",
    entrypoint: "./build/worker.mjs",
    workersDev: false,
    triggers: [
      triggers.scheduled({
        schedule: "* * * * *",
      }),
    ],
  },
});
