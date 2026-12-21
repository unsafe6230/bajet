<script setup lang="ts">
import { useToast } from "@nuxt/ui/composables/useToast";
import { computed, ref, watch } from "vue";
import { z } from "zod";

import { t } from "@/i18n/id";
import {
  ACCOUNT_TYPE_GROUPS,
  accountKindLabelKey,
  isLiabilityAccountKind,
  isOnBudgetAccountKind,
  kindsInGroup,
} from "@/lib/accounts";
import { icons } from "@/lib/icons";
import { minorToWire, parseAmountInput } from "@/lib/money";
import { useCreateAccountMutation } from "@/queries/ledger";

type Step = "method" | "form" | "type";

const props = defineProps<{ open: boolean; budgetId: string }>();
const emit = defineEmits<{ close: []; saved: [] }>();

const toast = useToast();
const createAccount = useCreateAccountMutation();
const step = ref<Step>("method");
const form = ref({ name: "", kind: "", opening_balance: "" });

const modalOpen = computed({
  get: () => props.open,
  set: (value: boolean) => {
    if (!value) {
      emit("close");
    }
  },
});

const title = computed(() => {
  if (step.value === "form") {
    return t("account.unlinkedTitle");
  }
  return step.value === "type" ? t("account.selectTypeTitle") : t("account.add");
});

const schema = computed(() =>
  z.object({
    name: z.string().trim().min(1, t("account.nameRequired")),
    kind: z.string().min(1, t("account.kindRequired")),
    opening_balance: z.string().trim().min(1, t("account.openingRequired")),
  }),
);

const groups = computed(() =>
  ACCOUNT_TYPE_GROUPS.map((group) => ({
    id: group.id,
    label: t(group.labelKey),
    hint: t(group.hintKey),
    items: kindsInGroup(group.id).map((kind) => ({ value: kind.value, label: t(kind.labelKey) })),
  })),
);

const selectedKindLabel = computed(() => {
  const key = accountKindLabelKey(form.value.kind);
  return key ? t(key) : "";
});

const liability = computed(() => isLiabilityAccountKind(form.value.kind));

const canSubmit = computed(
  () =>
    form.value.name.trim() !== "" &&
    form.value.kind !== "" &&
    form.value.opening_balance.trim() !== "" &&
    parseAmountInput(form.value.opening_balance) !== null,
);

watch(
  () => props.open,
  (open) => {
    if (open) {
      step.value = "method";
      form.value = { name: "", kind: "", opening_balance: "" };
    }
  },
);

function chooseUnlinked(): void {
  step.value = "form";
}

function chooseType(value: string): void {
  form.value.kind = value;
  step.value = "form";
}

function submitAdd(): void {
  const parsed = parseAmountInput(form.value.opening_balance);
  if (!canSubmit.value || parsed === null) {
    return;
  }
  const signed = isLiabilityAccountKind(form.value.kind) ? -Math.abs(parsed) : parsed;
  createAccount.mutate(
    {
      budgetId: props.budgetId,
      body: {
        name: form.value.name.trim(),
        kind: form.value.kind,
        opening_balance: minorToWire(signed),
        is_on_budget: isOnBudgetAccountKind(form.value.kind),
      },
    },
    {
      onSuccess: () => {
        toast.add({ title: t("common.saved"), duration: 3000 });
        emit("saved");
        emit("close");
      },
    },
  );
}
</script>

<template>
  <UModal v-model:open="modalOpen" :title="title" :dismissible="false">
    <template #body>
      <div v-if="step === 'method'" class="space-y-4">
        <p class="text-muted text-sm">{{ t("account.addIntro") }}</p>
        <div class="space-y-3">
          <UButton
            color="neutral"
            variant="outline"
            block
            disabled
            class="h-auto w-full justify-start gap-3 p-4 text-left">
            <div class="flex w-full items-start gap-3">
              <UIcon :name="icons.link" class="text-muted mt-0.5 size-5 shrink-0" />
              <div class="min-w-0 flex-1">
                <div class="flex items-start justify-between gap-2">
                  <span class="text-highlighted font-semibold">{{ t("account.linked") }}</span>
                  <UBadge color="neutral" variant="subtle" size="sm" :label="t('account.linkedUnavailable')" />
                </div>
                <p class="text-muted mt-0.5 text-xs font-normal">{{ t("account.linkedHint") }}</p>
              </div>
            </div>
          </UButton>
          <UButton
            color="primary"
            variant="soft"
            block
            class="h-auto w-full justify-start gap-3 p-4 text-left"
            @click="chooseUnlinked">
            <div class="flex w-full items-start gap-3">
              <UIcon :name="icons.unlink" class="mt-0.5 size-5 shrink-0" />
              <div class="min-w-0 flex-1">
                <span class="text-highlighted block font-semibold">{{ t("account.unlinked") }}</span>
                <p class="text-muted mt-0.5 text-xs font-normal">{{ t("account.unlinkedHint") }}</p>
              </div>
            </div>
          </UButton>
        </div>
      </div>

      <div v-else-if="step === 'form'" class="space-y-4">
        <UButton
          color="neutral"
          variant="ghost"
          size="xs"
          :icon="icons.previous"
          :label="t('common.back')"
          @click="step = 'method'" />
        <p class="text-muted text-sm">{{ t("account.unlinkedIntro") }}</p>
        <UForm :schema="schema" :state="form" class="space-y-4" @submit="submitAdd">
          <UFormField :label="t('account.nickname')" name="name" required>
            <UInput v-model="form.name" class="w-full" autofocus :placeholder="t('account.nicknamePlaceholder')" />
          </UFormField>
          <UFormField :label="t('account.typeQuestion')" name="kind" required>
            <UButton
              color="neutral"
              variant="outline"
              block
              class="justify-between"
              :label="selectedKindLabel || t('account.chooseType')"
              :trailing-icon="icons.next"
              :aria-label="t('account.chooseType')"
              @click="step = 'type'" />
          </UFormField>
          <UFormField
            :label="t('account.currentBalance')"
            name="opening_balance"
            required
            :hint="liability ? t('account.balanceSignHint') : ''">
            <UInput v-model="form.opening_balance" inputmode="decimal" class="w-full text-right tabular-nums" />
          </UFormField>
        </UForm>
      </div>

      <div v-else class="space-y-4">
        <UButton
          color="neutral"
          variant="ghost"
          size="xs"
          :icon="icons.previous"
          :label="t('common.back')"
          @click="step = 'form'" />
        <div v-for="group in groups" :key="group.id" class="space-y-2">
          <div>
            <h3 class="text-highlighted text-sm font-semibold">{{ group.label }}</h3>
            <p class="text-muted text-xs">{{ group.hint }}</p>
          </div>
          <div class="space-y-1.5">
            <UButton
              v-for="option in group.items"
              :key="option.value"
              color="neutral"
              :variant="form.kind === option.value ? 'soft' : 'outline'"
              block
              class="justify-start px-4 py-3 text-sm font-medium"
              :label="option.label"
              @click="chooseType(option.value)" />
          </div>
        </div>
      </div>
    </template>
    <template #footer>
      <div class="flex w-full justify-end gap-2">
        <UButton color="neutral" variant="ghost" :label="t('common.cancel')" @click="emit('close')" />
        <UButton
          v-if="step === 'form'"
          :label="t('common.save')"
          :loading="createAccount.isPending.value"
          :disabled="!canSubmit"
          @click="submitAdd" />
      </div>
    </template>
  </UModal>
</template>
