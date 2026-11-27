import { defineConfig, loadEnv } from "vite";
import react from "@vitejs/plugin-react";

export default defineConfig(({ mode }) => {
  const target = loadEnv(mode, ".", "").EIGENTSAR_GO_ORIGIN || "http://127.0.0.1:8000";
  return {
    plugins: [react()],
    server: {
      proxy: { "/api": target, "/dataset": target },
    },
  };
});
