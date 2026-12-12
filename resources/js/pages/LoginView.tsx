import { defineComponent } from "vue";

import AuthLayout from "@/layouts/AuthLayout";

export default defineComponent({
  name: "LoginView",
  setup() {
    return () => (
      <AuthLayout title="Masuk" subtitle="Login akan tersedia pada fase berikutnya.">
        <div class="border-default rounded-lg border p-5">
          <p class="text-muted text-sm">Belum ada akun di instalasi ini.</p>
        </div>
      </AuthLayout>
    );
  },
});
