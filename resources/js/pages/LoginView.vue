<script setup lang="ts">
import { computed, reactive, ref } from "vue";
import { useRouter } from "vue-router";

import AuthLayout from "@/layouts/AuthLayout.vue";
import { RequestError } from "@/lib/http";
import { resetSession } from "@/lib/session";
import { loginWithPasskey, passkeySupported } from "@/lib/webauthn";
import { useLoginMutation } from "@/queries/auth";
import { currentMonth } from "@/router";

const fieldClass =
  "border-default bg-default text-highlighted focus-visible:outline-primary w-full rounded-md border px-3 py-2 text-sm";

const router = useRouter();
const login = useLoginMutation();
const error = ref("");
const credentials = reactive({ username: "", password: "" });
const canUsePasskey = computed(() => passkeySupported());
const pending = computed(() => login.isPending.value);

async function afterLogin() {
  resetSession();
  await router.push(`/budget/${currentMonth()}`);
}

function reason(cause: unknown, fallback: string): string {
  return cause instanceof RequestError ? (cause.problem?.message ?? cause.message) : fallback;
}

async function submit() {
  error.value = "";
  try {
    await login.mutateAsync({ ...credentials });
    await afterLogin();
  } catch (cause) {
    error.value = reason(cause, "Gagal masuk.");
  }
}

async function withPasskey() {
  error.value = "";
  try {
    await loginWithPasskey();
    await afterLogin();
  } catch (cause) {
    error.value = reason(cause, "Passkey gagal dipakai.");
  }
}
</script>

<template>
  <AuthLayout title="Masuk" subtitle="Pakai akun yang sudah dibuat admin.">
    <form class="border-default space-y-4 rounded-lg border p-5" @submit.prevent="submit">
      <label class="block">
        <span class="text-highlighted mb-1.5 block text-sm font-medium">Nama pengguna</span>
        <input v-model="credentials.username" :class="fieldClass" autocomplete="username" />
      </label>
      <label class="block">
        <span class="text-highlighted mb-1.5 block text-sm font-medium">Kata sandi</span>
        <input v-model="credentials.password" :class="fieldClass" type="password" autocomplete="current-password" />
        <span v-if="error" role="alert" class="text-error mt-1 block text-xs">{{ error }}</span>
      </label>
      <button
        type="submit"
        :disabled="pending"
        class="bg-primary text-inverted w-full rounded-md px-3 py-2 text-sm font-medium disabled:opacity-60">
        {{ pending ? "Masuk…" : "Masuk" }}
      </button>
    </form>
    <button
      v-if="canUsePasskey"
      type="button"
      class="border-default mt-3 w-full rounded-md border px-3 py-2 text-sm font-medium"
      @click="withPasskey">
      Masuk dengan passkey
    </button>
  </AuthLayout>
</template>
