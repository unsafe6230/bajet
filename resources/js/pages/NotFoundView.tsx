import { defineComponent } from "vue";
import { RouterLink } from "vue-router";

import AppLayout from "@/layouts/AppLayout";

export default defineComponent({
  name: "NotFoundView",
  setup() {
    return () => (
      <AppLayout>
        <h1 class="text-highlighted text-2xl font-semibold tracking-tight">Halaman tidak ditemukan</h1>
        <p class="text-muted mt-2 text-sm">Alamat ini tidak ada.</p>
        <RouterLink to="/" class="text-primary mt-6 inline-block text-sm font-medium">
          Kembali ke anggaran
        </RouterLink>
      </AppLayout>
    );
  },
});
