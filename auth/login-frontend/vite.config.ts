import { fileURLToPath, URL } from "node:url";
import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

export default defineConfig(({ mode }) => ({
  plugins: [react()],
  define: {
    "process.env.NODE_ENV": JSON.stringify(mode === "production" ? "production" : "development"),
  },
  server: {
    port: 5175,
    strictPort: true,
  },
  build: {
    lib: {
      entry: fileURLToPath(new URL("src/lib.tsx", import.meta.url)),
      formats: ["es"],
      fileName: () => "auth-login.js",
    },
    cssCodeSplit: false,
    sourcemap: false,
    target: "es2022",
  },
}));
