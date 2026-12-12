import { defineComponent, reactive, ref } from "vue";
import { useRouter } from "vue-router";

import AuthLayout from "@/layouts/AuthLayout";
import { RequestError } from "@/lib/http";
import { useSetupMutation } from "@/queries/auth";
import { currentMonth } from "@/router";

const fieldClass =
  "border-default bg-default text-highlighted focus-visible:outline-primary w-full rounded-md border px-3 py-2 text-sm";

export default defineComponent({
  name: "SetupView",
  setup() {
    const router = useRouter();
    const setup = useSetupMutation();
    const error = ref("");
    const form = reactive({ username: "", display_name: "", password: "", budget_name: "Rumah" });

    async function submit(event: Event) {
      event.preventDefault();
      error.value = "";
      try {
        await setup.mutateAsync({ ...form });
        await router.push(`/budget/${currentMonth()}`);
      } catch (cause) {
        if (cause instanceof RequestError) {
          error.value = cause.problem?.message ?? cause.message;
          return;
        }
        error.value = "Penyiapan gagal. Coba lagi.";
      }
    }

    return () => (
      <AuthLayout title="Mulai" subtitle="Buat akun admin dan anggaran pertama.">
        <form class="border-default space-y-4 rounded-lg border p-5" onSubmit={submit}>
          <label class="block">
            <span class="text-highlighted mb-1.5 block text-sm font-medium">Nama pengguna</span>
            <input
              class={fieldClass}
              autocomplete="username"
              value={form.username}
              onInput={(event) => (form.username = (event.target as HTMLInputElement).value)}
            />
          </label>
          <label class="block">
            <span class="text-highlighted mb-1.5 block text-sm font-medium">Nama tampilan</span>
            <input
              class={fieldClass}
              value={form.display_name}
              onInput={(event) => (form.display_name = (event.target as HTMLInputElement).value)}
            />
          </label>
          <label class="block">
            <span class="text-highlighted mb-1.5 block text-sm font-medium">Kata sandi</span>
            <input
              class={fieldClass}
              type="password"
              autocomplete="new-password"
              value={form.password}
              onInput={(event) => (form.password = (event.target as HTMLInputElement).value)}
            />
            <span class="text-muted mt-1 block text-xs">Minimal 12 karakter.</span>
            {error.value ? (
              <span role="alert" class="text-error mt-1 block text-xs">
                {error.value}
              </span>
            ) : null}
          </label>
          <label class="block">
            <span class="text-highlighted mb-1.5 block text-sm font-medium">Nama anggaran</span>
            <input
              class={fieldClass}
              value={form.budget_name}
              onInput={(event) => (form.budget_name = (event.target as HTMLInputElement).value)}
            />
          </label>
          <button
            type="submit"
            disabled={setup.isPending.value}
            class="bg-primary text-inverted w-full rounded-md px-3 py-2 text-sm font-medium disabled:opacity-60">
            {setup.isPending.value ? "Menyiapkan…" : "Mulai pakai Bajet"}
          </button>
        </form>
      </AuthLayout>
    );
  },
});
