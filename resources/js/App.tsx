import { defineComponent } from "vue";
import { RouterView } from "vue-router";

import BaseLayout from "@/layouts/BaseLayout";

export default defineComponent({
  name: "App",
  setup() {
    return () => (
      <BaseLayout>
        <RouterView />
      </BaseLayout>
    );
  },
});
