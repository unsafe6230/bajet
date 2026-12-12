<script setup lang="ts">
import { computed, reactive, ref } from "vue";
import { useRouter } from "vue-router";

import AuthLayout from "@/layouts/AuthLayout.vue";
import { RequestError } from "@/lib/http";
import { useSetupMutation } from "@/queries/auth";
import { currentMonth } from "@/router";

const fieldClass =
  "border-default bg-default text-highlighted focus-visible:outline-primary w-full rounded-md border px-3 py-2 text-sm";

const router = useRouter();
const setup = useSetupMutation();
const error = ref("");
const form = reactive({ username: "", display_name: "", password: "", budget_name: "Rumah" });
const pending = computed(() => setup.isPending.value);

async function submit() {
  error.value = "";
  try {
    await setup.mutateAsync({ ...form });
    await router.push(`/budget/${currentMonth()}`);
  } catch (cause) {
    error.value =
      cause instanceof RequestError ? (cause.problem?.message ?? cause.message) : "Penyiapan gagal. Coba lagi.";
  }
}
</script>

<template>
  <AuthLayout title="Mulai" subtitle="Buat akun admin dan anggaran pertama.">
    <form class="border-default space-y-4 rounded-lg border p-5" @submit.prevent="submit">
      <label class="block">
        <span class="text-highlighted mb-1.5 block text-sm font-medium">Nama pengguna</span>
        <input v-model="form.username" :class="fieldClass" autocomplete="username" />
      </label>
      <label class="block">
        <span class="text-highlighted mb-1.5 block text-sm font-medium">Nama tampilan</span>
        <input v-model="form.display_name" :class="fieldClass" />
      </label>
      <label class="block">
        <span class="text-highlighted mb-1.5 block text-sm font-medium">Kata sandi</span>
        <input v-model="form.password" :class="fieldClass" type="password" autocomplete="new-password" />
        <span class="text-muted mt-1 block text-xs">Minimal 12 karakter.</span>
        <span v-if="error" role="alert" class="text-error mt-1 block text-xs">{{ error }}</span>
      </label>
      <label class="block">
        <span class="text-highlighted mb-1.5 block text-sm font-medium">Nama anggaran</span>
        <input v-model="form.budget_name" :class="fieldClass" />
      </label>
      <button
        type="submit"
        :disabled="pending"
        class="bg-primary text-inverted w-full rounded-md px-3 py-2 text-sm font-medium disabled:opacity-60">
        {{ pending ? "Menyiapkan…" : "Mulai pakai Bajet" }}
      </button>
    </form>
  </AuthLayout>
</template>
