import { bindings, defineConfig, triggers } from "cf/config";

export default defineConfig({
  worker: {
    name: "queues-producer",
    compatibilityDate: "2022-05-13",
    compatibilityFlags: ["streams_enable_constructors"],
    entrypoint: "./build/worker.mjs",
    triggers: [
      triggers.queue({
        deadLetterQueue: "my-queue-dlq",
        maxBatchSize: 1,
        maxBatchTimeout: 30,
        maxRetries: 10,
        name: "my-queue",
      }),
    ],
    env: {
      QUEUE: bindings.queue({
        name: "my-queue",
      }),
    },
  },
});
