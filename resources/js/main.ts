import ui from "@nuxt/ui/vue-plugin";
import { VueQueryPlugin } from "@tanstack/vue-query";
import { createApp } from "vue";
import "@fontsource-variable/geist";
import "@fontsource-variable/geist-mono";

import "../css/global.css";
import App from "./App.vue";
import { router } from "./router";

createApp(App).use(router).use(VueQueryPlugin).use(ui).mount("#app");
