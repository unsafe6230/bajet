<script setup lang="ts">
import { computed, ref } from "vue";

import { t } from "@/i18n/id";
import { useActiveBudgetId, useActiveBudgetSummary } from "@/lib/activeBudget";
import { icons } from "@/lib/icons";
import { useBudgetsQuery } from "@/queries/budget";
import { useAddMemberMutation, useMembersQuery, useRemoveMemberMutation } from "@/queries/ledger";

const budgets = useBudgetsQuery();
const budgetId = useActiveBudgetId(budgets);
const members = useMembersQuery(budgetId);
const addMember = useAddMemberMutation();
const removeMember = useRemoveMemberMutation();

const inviteName = ref("");
const inviteRole = ref("member");

const usernameOptions = computed(() => (members.data.value?.items ?? []).map((member) => member.username));
const roleOptions = computed(() => [
  { label: t("settings.membersRoleMember"), value: "member" },
  { label: t("settings.membersRoleOwner"), value: "owner" },
]);

function roleLabel(role: string): string {
  return roleOptions.value.find((entry) => entry.value === role)?.label ?? role;
}

function invite(): void {
  const username = inviteName.value.trim();
  if (username === "") {
    return;
  }
  addMember.mutate(
    { budgetId: budgetId.value, username, role: inviteRole.value },
    { onSuccess: () => (inviteName.value = "") },
  );
}
</script>

<template>
  <UCard>
    <template #header>
      <h2 class="text-highlighted text-sm font-semibold">{{ t("settings.members") }}</h2>
    </template>

    <div class="flex flex-wrap items-end gap-2">
      <USelectMenu
        v-model="inviteName"
        :items="usernameOptions"
        create-item="always"
        search-input
        :placeholder="t('settings.invite')"
        :aria-label="t('settings.invite')"
        class="min-w-56 flex-1" />
      <USelectMenu v-model="inviteRole" :items="roleOptions" label-key="label" value-key="value" class="w-36" />
      <UButton
        :icon="icons.add"
        :label="t('settings.inviteButton')"
        :loading="addMember.isPending.value"
        @click="invite" />
    </div>

    <UEmpty
      v-if="(members.data.value?.items ?? []).length === 0"
      :title="t('common.empty')"
      :icon="icons.empty"
      size="sm"
      variant="naked" />

    <ul v-else class="mt-4 space-y-3">
      <li
        v-for="member in members.data.value?.items ?? []"
        :key="member.user_public_id"
        class="flex items-center justify-between gap-3">
        <UUser :name="member.display_name" :description="member.username" size="sm" />
        <div class="flex items-center gap-2">
          <UBadge color="neutral" variant="subtle" size="sm" :label="roleLabel(member.role)" />
          <UButton
            :icon="icons.delete"
            color="error"
            variant="ghost"
            size="xs"
            :aria-label="`${t('settings.removeMember')} ${member.username}`"
            @click="removeMember.mutate({ budgetId, userId: member.user_public_id })" />
        </div>
      </li>
    </ul>
  </UCard>
</template>
