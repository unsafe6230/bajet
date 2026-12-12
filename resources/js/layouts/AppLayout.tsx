import { defineComponent } from "vue";

export default defineComponent({
  name: "AppLayout",
  setup(_props, { slots }) {
    return () => (
      <div id="main-content" class="bg-default text-default flex min-h-dvh">
        <aside class="border-default hidden w-60 border-r p-4 lg:block" aria-label="Navigasi utama">
          <p class="text-highlighted text-sm font-semibold">Bajet</p>
        </aside>
        <main class="min-w-0 flex-1 p-6 sm:p-10">{slots.default?.()}</main>
      </div>
    );
  },
});
