import ui from "@nuxt/ui/vue-plugin";
import { VueQueryPlugin } from "@tanstack/vue-query";
import { createApp } from "vue";

import "../css/global.css";
import App from "./App";
import { router } from "./router";

createApp(App).use(router).use(VueQueryPlugin).use(ui).mount("#app");
