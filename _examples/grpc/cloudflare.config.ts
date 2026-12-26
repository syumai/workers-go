import { defineConfig, triggers } from "cf/config";

export default defineConfig({
  worker: {
    name: "workers-go-grpc",
    compatibilityDate: "2026-12-16",
    entrypoint: "./build/worker.mjs",
    triggers: [triggers.connect({ protocol: "tcp", port: 8788 })],
  },
});
