import UApp from "@nuxt/ui/components/App.vue";
import { defineComponent } from "vue";

export default defineComponent({
  name: "BaseLayout",
  setup(_props, { slots }) {
    return () => <UApp>{slots.default?.()}</UApp>;
  },
});
