import { defineComponent } from "vue";

import AuthLayout from "@/layouts/AuthLayout";

export default defineComponent({
  name: "SetupView",
  setup() {
    return () => (
      <AuthLayout title="Mulai" subtitle="Penyiapan akun dan anggaran menyusul.">
        <div class="border-default rounded-lg border p-5">
          <p class="text-muted text-sm">Instalasi ini belum memiliki data.</p>
        </div>
      </AuthLayout>
    );
  },
});
