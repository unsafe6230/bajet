import { defineComponent, reactive, ref } from "vue";
import { computed } from "vue";
import { useRouter } from "vue-router";

import AuthLayout from "@/layouts/AuthLayout";
import { RequestError } from "@/lib/http";
import { resetSession } from "@/lib/session";
import { loginWithPasskey, passkeySupported } from "@/lib/webauthn";
import { useLoginMutation } from "@/queries/auth";
import { currentMonth } from "@/router";

const fieldClass =
  "border-default bg-default text-highlighted focus-visible:outline-primary w-full rounded-md border px-3 py-2 text-sm";

export default defineComponent({
  name: "LoginView",
  setup() {
    const router = useRouter();
    const login = useLoginMutation();
    const error = ref("");
    const credentials = reactive({ username: "", password: "" });
    const canUsePasskey = computed(() => passkeySupported());

    async function afterLogin() {
      resetSession();
      await router.push(`/budget/${currentMonth()}`);
    }

    async function submit(event: Event) {
      event.preventDefault();
      error.value = "";
      try {
        await login.mutateAsync({ ...credentials });
        await afterLogin();
      } catch (cause) {
        error.value = cause instanceof RequestError ? (cause.problem?.message ?? cause.message) : "Gagal masuk.";
      }
    }

    async function withPasskey() {
      error.value = "";
      try {
        await loginWithPasskey();
        await afterLogin();
      } catch (cause) {
        error.value =
          cause instanceof RequestError ? (cause.problem?.message ?? cause.message) : "Passkey gagal dipakai.";
      }
    }

    return () => (
      <AuthLayout title="Masuk" subtitle="Pakai akun yang sudah dibuat admin.">
        <form class="border-default space-y-4 rounded-lg border p-5" onSubmit={submit}>
          <label class="block">
            <span class="text-highlighted mb-1.5 block text-sm font-medium">Nama pengguna</span>
            <input
              class={fieldClass}
              autocomplete="username"
              value={credentials.username}
              onInput={(event) => (credentials.username = (event.target as HTMLInputElement).value)}
            />
          </label>
          <label class="block">
            <span class="text-highlighted mb-1.5 block text-sm font-medium">Kata sandi</span>
            <input
              class={fieldClass}
              type="password"
              autocomplete="current-password"
              value={credentials.password}
              onInput={(event) => (credentials.password = (event.target as HTMLInputElement).value)}
            />
            {error.value ? (
              <span role="alert" class="text-error mt-1 block text-xs">
                {error.value}
              </span>
            ) : null}
          </label>
          <button
            type="submit"
            disabled={login.isPending.value}
            class="bg-primary text-inverted w-full rounded-md px-3 py-2 text-sm font-medium disabled:opacity-60">
            {login.isPending.value ? "Masuk…" : "Masuk"}
          </button>
        </form>
        {canUsePasskey.value ? (
          <button
            type="button"
            onClick={withPasskey}
            class="border-default mt-3 w-full rounded-md border px-3 py-2 text-sm font-medium">
            Masuk dengan passkey
          </button>
        ) : null}
      </AuthLayout>
    );
  },
});
