<script setup lang="ts">
import type { SelectMenuItem } from "@nuxt/ui";
import { useToast } from "@nuxt/ui/composables/useToast";
import { computed, ref, watch } from "vue";

import { t } from "@/i18n/id";
import {
  ACCOUNT_KINDS,
  ACCOUNT_TYPE_GROUPS,
  isLiabilityAccountKind,
  isOnBudgetAccountKind,
  kindsInGroup,
} from "@/lib/accounts";
import { icons } from "@/lib/icons";
import { minorToWire, parseAmountInput } from "@/lib/money";
import { useCreateAccountMutation } from "@/queries/ledger";

const props = defineProps<{ open: boolean; budgetId: string }>();
const emit = defineEmits<{ close: []; saved: [] }>();

const toast = useToast();
const createAccount = useCreateAccountMutation();
const form = ref({ name: "", kind: "", opening_balance: "" });

const modalOpen = computed({
  get: () => props.open,
  set: (value: boolean) => {
    if (!value) {
      emit("close");
    }
  },
});

const title = computed(() => t("account.unlinkedTitle"));

const groups = computed(() =>
  ACCOUNT_TYPE_GROUPS.map((group) => ({
    id: group.id,
    label: t(group.labelKey),
    hint: t(group.hintKey),
    items: kindsInGroup(group.id).map((kind) => ({ value: kind.value, label: t(kind.labelKey) })),
  })),
);

const kindItems = computed<SelectMenuItem[]>(() =>
  groups.value.flatMap((group): SelectMenuItem[] => [
    { type: "label", label: group.label },
    ...group.items.map((item) => ({ label: item.label, value: item.value })),
  ]),
);

const kindHint = computed(() => {
  const selected = ACCOUNT_KINDS.find((kind) => kind.value === form.value.kind);
  const group = groups.value.find((entry) => entry.id === selected?.group);
  return group?.hint ?? "";
});

const attempted = ref(false);
const nameError = computed(() => (attempted.value && form.value.name.trim() === "" ? t("account.nameRequired") : ""));
const kindError = computed(() => (attempted.value && form.value.kind === "" ? t("account.kindRequired") : ""));
const balanceError = computed(() => {
  if (!attempted.value) {
    return "";
  }
  if (form.value.opening_balance.trim() === "") {
    return t("account.openingRequired");
  }
  return parseAmountInput(form.value.opening_balance) === null ? t("account.openingInvalid") : "";
});

const liability = computed(() => isLiabilityAccountKind(form.value.kind));

watch(
  () => props.open,
  (open) => {
    if (open) {
      attempted.value = false;
      form.value = { name: "", kind: "", opening_balance: "" };
    }
  },
);

function submitAdd(): void {
  attempted.value = true;
  const parsed = parseAmountInput(form.value.opening_balance);
  if (nameError.value !== "" || kindError.value !== "" || balanceError.value !== "" || parsed === null) {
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
      <div class="space-y-4">
        <p class="text-muted text-sm">{{ t("account.unlinkedIntro") }}</p>
        <UForm :state="form" class="space-y-4" @submit="submitAdd">
          <UFormField :label="t('account.nickname')" name="name" required :error="nameError">
            <UInput v-model="form.name" class="w-full" autofocus :placeholder="t('account.nicknamePlaceholder')" />
          </UFormField>
          <UFormField :label="t('account.kind')" name="kind" required :error="kindError">
            <USelectMenu
              v-model="form.kind"
              :items="kindItems"
              value-key="value"
              :search-input="{ placeholder: t('account.searchType'), icon: icons.search }"
              :placeholder="t('account.chooseType')"
              class="w-full" />
            <p v-if="kindHint" class="text-muted mt-1.5 text-xs">{{ kindHint }}</p>
          </UFormField>
          <UFormField :label="t('account.currentBalance')" name="opening_balance" required :error="balanceError">
            <UInput v-model="form.opening_balance" inputmode="decimal" class="w-full text-right tabular-nums" />
            <p v-if="liability" class="text-muted mt-1.5 text-xs">{{ t("account.balanceSignHint") }}</p>
          </UFormField>
        </UForm>
      </div>
    </template>
    <template #footer>
      <div class="flex w-full justify-end gap-2">
        <UButton color="neutral" variant="ghost" :label="t('common.cancel')" @click="emit('close')" />
        <UButton :label="t('common.save')" :loading="createAccount.isPending.value" @click="submitAdd" />
      </div>
    </template>
  </UModal>
</template>
