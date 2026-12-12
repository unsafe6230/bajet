import { fileURLToPath, URL } from "node:url";

import ui from "@nuxt/ui/vite";
import tailwindcss from "@tailwindcss/vite";
import vue from "@vitejs/plugin-vue";
import vueJsx from "@vitejs/plugin-vue-jsx";
import { defineConfig } from "vite";

const root = fileURLToPath(new URL("./resources", import.meta.url));
const outDir = fileURLToPath(new URL("./public", import.meta.url));

export default defineConfig({
  root,
  plugins: [vue(), vueJsx(), ui(), tailwindcss()],
  resolve: { alias: { "@": fileURLToPath(new URL("./resources/js", import.meta.url)) } },
  build: { outDir, emptyOutDir: true },
  server: {
    port: 5173,
    proxy: {
      "/api": "http://localhost:8080",
      "/health": "http://localhost:8080",
      "/ready": "http://localhost:8080",
    },
  },
});
