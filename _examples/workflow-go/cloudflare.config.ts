import { bindings, defineConfig, exports } from "cf/config";

export default defineConfig({
  worker: {
    name: "workflow-go",
    compatibilityDate: "2024-04-01",
    entrypoint: "./build/worker.mjs",
    env: {
      MY_WORKFLOW: bindings.workflow({
        name: "my-workflow",
        worker: "workflow-go",
        exportName: "MyWorkflow",
      }),
    },
    exports: {
      MyWorkflow: exports.workflow({
        name: "my-workflow",
      }),
    },
  },
});
