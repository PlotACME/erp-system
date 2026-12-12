import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// The built app is served by the Go server in production; in development the
// API calls are proxied to the backend on its default port.
export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    proxy: {
      "/api": "http://localhost:3000",
    },
  },
  build: {
    outDir: "dist",
  },
});
