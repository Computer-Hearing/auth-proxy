import { fileURLToPath, URL } from "node:url";
import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

export default defineConfig(({ mode }) => ({
  plugins: [react()],
  define: {
    "process.env.NODE_ENV": JSON.stringify(mode === "production" ? "production" : "development"),
  },
  resolve: {
    alias: {
      "@shared": fileURLToPath(new URL("../../frontend/shared/src", import.meta.url)),
      "@contracts": fileURLToPath(new URL("../../contracts/gen/ts", import.meta.url)),
    },
  },
  server: {
    port: 5174,
    strictPort: true,
  },
  build: {
    lib: {
      entry: fileURLToPath(new URL("src/lib.tsx", import.meta.url)),
      formats: ["es"],
      fileName: () => "proxy-admin.js",
    },
    cssCodeSplit: false,
    sourcemap: false,
    target: "es2022",
  },
}));
