import { computed, defineComponent } from "vue";

import AppLayout from "@/layouts/AppLayout";

export default defineComponent({
  name: "BudgetView",
  props: { month: { type: String, required: true } },
  setup(props) {
    const label = computed(() => {
      const [year, month] = props.month.split("-");
      return `${month ?? ""}/${year ?? ""}`;
    });
    return () => (
      <AppLayout>
        <header class="mb-8">
          <p class="text-muted text-sm">Anggaran</p>
          <h1 class="text-highlighted text-2xl font-semibold tracking-tight">{label.value}</h1>
        </header>
        <section class="border-default rounded-lg border border-dashed p-8 text-center">
          <p class="text-highlighted font-medium">Belum ada data</p>
          <p class="text-muted mt-1 text-sm">Pos dan transaksi bulan ini akan muncul di sini.</p>
        </section>
      </AppLayout>
    );
  },
});
