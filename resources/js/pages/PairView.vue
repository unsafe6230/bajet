<script setup lang="ts">
import { computed, onMounted, onUnmounted, reactive, ref } from "vue";
import { useRoute, useRouter } from "vue-router";

import { t } from "@/i18n/id";
import { claimResponseSchema } from "@/lib/contracts/pairing";
import { requestJsonAt } from "@/lib/http";
import { icons } from "@/lib/icons";
import { normalizeServer, pairErrorMessage } from "@/lib/pairing";
import { isDesktop, onPairLink, storeToken, takePairLink, type PairLink } from "@/lib/platform";
import { resetSession } from "@/lib/session";
import { currentMonth } from "@/router";

const router = useRouter();
const route = useRoute();
const state = reactive({ server: "http://localhost:8080", code: "" });
const step = ref(0);
const busy = ref(false);
const error = ref("");
const serverError = ref("");
const codeError = ref("");
const desktop = isDesktop();
const steps = computed(() => [
  { title: t("pair.serverStep"), description: t("pair.serverStepHint") },
  { title: t("pair.codeStep"), description: t("pair.codeStepHint") },
]);

let applied = "";
let stopListening: (() => void) | undefined;

function cleanCode(value: string): string {
  return value.replace(/\D/g, "").slice(0, 6);
}

function applyLink(link: PairLink): void {
  if (link.code === "") {
    return;
  }
  state.server = normalizeServer(link.server) ?? state.server;
  state.code = cleanCode(link.code);
  step.value = 1;
  if (`${state.server}|${state.code}` !== applied) {
    applied = `${state.server}|${state.code}`;
    void submit();
  }
}

function next(): void {
  serverError.value = "";
  const server = normalizeServer(state.server);
  if (server === null) {
    serverError.value = t("pair.serverInvalid");
    return;
  }
  state.server = server;
  step.value = 1;
}

async function submit(): Promise<void> {
  if (busy.value) {
    return;
  }
  error.value = "";
  codeError.value = "";
  const server = normalizeServer(state.server);
  if (server === null) {
    step.value = 0;
    serverError.value = t("pair.serverInvalid");
    return;
  }
  if (!/^\d{6}$/.test(state.code)) {
    codeError.value = t("pair.codeInvalid");
    return;
  }
  if (!desktop) {
    error.value = t("pair.desktopOnly");
    return;
  }
  busy.value = true;
  try {
    const claimed = await requestJsonAt(server, "/api/v1/device-pairings/claim", claimResponseSchema, {
      method: "POST",
      body: { code: state.code, device_name: "Bajet Desktop" },
    });
    await storeToken(claimed.token, server);
    resetSession();
    await router.replace(`/budget/${currentMonth()}`);
  } catch (cause) {
    error.value = pairErrorMessage(cause);
  } finally {
    busy.value = false;
  }
}

onMounted(() => {
  void takePairLink().then((link) => {
    if (link !== null) {
      applyLink(link);
    }
  });
  stopListening = onPairLink(applyLink);
  const queryCode = route.query.code;
  const queryServer = route.query.server;
  if (typeof queryCode === "string" && /^\d{6}$/.test(queryCode)) {
    if (typeof queryServer === "string") {
      state.server = normalizeServer(queryServer) ?? state.server;
    }
    state.code = queryCode;
    step.value = 1;
    void submit();
  }
});

onUnmounted(() => stopListening?.());
</script>

<template>
  <UContainer class="flex min-h-dvh items-center justify-center py-10">
    <UCard class="w-full max-w-md">
      <template #header>
        <div class="text-center">
          <span
            class="bg-primary text-inverted mb-4 inline-grid size-11 place-items-center rounded-xl text-sm font-bold"
            >B</span
          >
          <h1 class="text-highlighted text-2xl font-semibold tracking-tight">{{ t("pair.title") }}</h1>
          <p class="text-muted mt-1.5 text-sm">{{ t("pair.subtitle") }}</p>
        </div>
      </template>

      <div class="space-y-5">
        <UStepper v-model="step" :items="steps" :linear="false" size="sm" />

        <UAlert v-if="error" color="error" variant="subtle" :icon="icons.error" :title="error" />

        <UForm :state="state" class="space-y-4" @submit="step === 0 ? next() : submit()">
          <UFormField v-if="step === 0" :label="t('pair.server')" :error="serverError || undefined" required>
            <UInput
              v-model="state.server"
              inputmode="url"
              autocomplete="url"
              :placeholder="t('pair.serverPlaceholder')"
              class="w-full" />
          </UFormField>

          <UFormField v-else :label="t('pair.code')" :error="codeError || undefined" required>
            <UInput
              :model-value="state.code"
              inputmode="numeric"
              autocomplete="one-time-code"
              maxlength="6"
              :placeholder="t('pair.codePlaceholder')"
              class="w-full text-center font-mono text-lg tracking-[0.4em]"
              @update:model-value="state.code = cleanCode(String($event))" />
          </UFormField>

          <div class="flex flex-col gap-2">
            <UButton v-if="step === 0" type="submit" block :label="t('pair.next')" />
            <UButton
              v-else
              type="submit"
              block
              :loading="busy"
              :disabled="!desktop"
              :label="busy ? t('pair.pending') : t('pair.submit')" />
            <UButton
              v-if="error"
              color="neutral"
              variant="outline"
              block
              :icon="icons.refresh"
              :label="t('common.retry')"
              @click="submit" />
            <UButton
              v-if="step === 1"
              color="neutral"
              variant="ghost"
              block
              :label="t('pair.back')"
              @click="step = 0" />
          </div>
        </UForm>

        <p class="text-muted text-center text-xs">{{ t("pair.hint") }}</p>
      </div>

      <template #footer>
        <p class="text-muted text-center text-xs">{{ t("app.name") }}</p>
      </template>
    </UCard>
  </UContainer>
</template>
