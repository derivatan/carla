import { defineConfig } from "vite";
import vue from "@vitejs/plugin-vue";

// During `npm run dev`, proxy /api to the backend so local development mirrors
// the nginx setup used in production (where /api/... -> backend:8081/...).
export default defineConfig({
  plugins: [vue()],
  server: {
    proxy: {
      "/api": {
        target: "http://localhost:8081",
        changeOrigin: true,
        rewrite: (path) => path.replace(/^\/api/, ""),
      },
    },
  },
});
