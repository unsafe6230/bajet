import { mkdirSync, writeFileSync } from "node:fs";
import { fileURLToPath, URL } from "node:url";

import ui from "@nuxt/ui/vite";
import tailwindcss from "@tailwindcss/vite";
import vue from "@vitejs/plugin-vue";
import { defineConfig } from "vite";
import { VitePWA } from "vite-plugin-pwa";

import { nuxtUiIcons } from "./resources/js/lib/icons";

const root = fileURLToPath(new URL("./resources", import.meta.url));
const outDir = fileURLToPath(new URL("./internal/web/public", import.meta.url));

export default defineConfig({
  root,
  plugins: [
    vue(),
    {
      name: "keep-public-placeholder",
      closeBundle() {
        mkdirSync(outDir, { recursive: true });
        writeFileSync(`${outDir}/.gitkeep`, "");
      },
    },
    ui({
      ui: {
        colors: { primary: "sky", neutral: "mist" },
        icons: nuxtUiIcons,
        button: { defaultVariants: { variant: "soft" } },
        badge: { defaultVariants: { variant: "soft" } },
        input: { defaultVariants: { variant: "soft" } },
        select: { defaultVariants: { variant: "soft" } },
        textarea: { defaultVariants: { variant: "soft" } },
        selectMenu: { defaultVariants: { variant: "soft" } },
        inputMenu: { defaultVariants: { variant: "soft" } },
        inputNumber: { defaultVariants: { variant: "soft" } },
        inputTags: { defaultVariants: { variant: "soft" } },
        inputDate: { defaultVariants: { variant: "soft" } },
        inputTime: { defaultVariants: { variant: "soft" } },
        pinInput: { defaultVariants: { variant: "soft" } },
      },
    }),
    tailwindcss(),
    VitePWA({
      injectRegister: false,
      includeAssets: ["favicon.ico", "favicon.svg", "apple-touch-icon.png", "icons/*.png"],
      manifest: {
        name: "Bajet",
        short_name: "Bajet",
        description: "Anggaran rumah tangga, satu tempat.",
        lang: "id",
        start_url: "/",
        scope: "/",
        display: "standalone",
        orientation: "portrait-primary",
        theme_color: "#0ea5e9",
        background_color: "#0f172a",
        icons: [
          { src: "icons/pwa-192.png", sizes: "192x192", type: "image/png", purpose: "any" },
          { src: "icons/pwa-512.png", sizes: "512x512", type: "image/png", purpose: "any" },
          { src: "icons/maskable-512.png", sizes: "512x512", type: "image/png", purpose: "maskable" },
        ],
      },
      workbox: {
        cleanupOutdatedCaches: true,
        globPatterns: ["**/*.{js,css,html,ico,png,svg,woff2,webmanifest}"],
        navigateFallback: "index.html",
        navigateFallbackDenylist: [/^\/api\//, /^\/health$/, /^\/ready$/],
        runtimeCaching: [
          {
            urlPattern: ({ url }) =>
              url.pathname.startsWith("/api/") || url.pathname === "/health" || url.pathname === "/ready",
            handler: "NetworkOnly",
          },
        ],
      },
      devOptions: { enabled: false },
    }),
  ],
  resolve: { alias: { "@": fileURLToPath(new URL("./resources/js", import.meta.url)) } },
  build: { outDir, emptyOutDir: true },
  server: {
    port: 5173,
    proxy: { "/api": "http://localhost:8080", "/health": "http://localhost:8080", "/ready": "http://localhost:8080" },
  },
});
