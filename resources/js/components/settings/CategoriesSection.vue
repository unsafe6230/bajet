<script setup lang="ts">
import { computed, ref } from "vue";

import SwipeRow from "@/components/SwipeRow.vue";
import { t } from "@/i18n/id";
import type { Category, CategoryGroup } from "@/lib/contracts/ledger";
import { icons } from "@/lib/icons";
import { useBudgetsQuery } from "@/queries/budget";
import {
  useCategoriesQuery,
  useCreateCategoryMutation,
  useCreateGroupMutation,
  useDeleteCategoryMutation,
  useDeleteGroupMutation,
  useUpdateCategoryMutation,
  useUpdateGroupMutation,
} from "@/queries/ledger";

interface Column {
  id: string;
  header: string;
}

const columns: Column[] = [
  { id: "name", header: t("common.name") },
  { id: "order", header: t("settings.order") },
  { id: "actions", header: "" },
];

const categoryColumns: Column[] = [
  { id: "name", header: t("common.name") },
  { id: "group", header: t("budget.group") },
  { id: "order", header: t("settings.order") },
  { id: "actions", header: t("common.actions") },
];

const budgets = useBudgetsQuery();
const budgetId = computed(() => budgets.data.value?.items[0]?.public_id ?? "");
const categoriesQuery = useCategoriesQuery(budgetId);

const groups = computed(() => categoriesQuery.data.value?.groups ?? []);
const categories = computed(() => categoriesQuery.data.value?.items ?? []);

const createGroup = useCreateGroupMutation();
const updateGroup = useUpdateGroupMutation();
const removeGroup = useDeleteGroupMutation();
const createCategory = useCreateCategoryMutation();
const updateCategory = useUpdateCategoryMutation();
const removeCategory = useDeleteCategoryMutation();

const groupOpen = ref(false);
const groupState = ref<{ id: string; name: string }>({ id: "", name: "" });

function openGroup(group?: CategoryGroup): void {
  groupState.value = { id: group?.public_id ?? "", name: group?.name ?? "" };
  groupOpen.value = true;
}

function submitGroup(): void {
  if (groupState.value.name.trim() === "") {
    return;
  }
  const body = { name: groupState.value.name.trim(), sort_order: groups.value.length };
  if (groupState.value.id === "") {
    createGroup.mutate({ budgetId: budgetId.value, body }, { onSuccess: () => (groupOpen.value = false) });
    return;
  }
  updateGroup.mutate(
    { budgetId: budgetId.value, groupId: groupState.value.id, body: { name: body.name } },
    { onSuccess: () => (groupOpen.value = false) },
  );
}

const categoryOpen = ref(false);
const categoryState = ref<{ id: string; groupId: string; name: string }>({ id: "", groupId: "", name: "" });

const groupOptions = computed(() => groups.value.map((group) => ({ label: group.name, value: group.public_id })));

function openCategory(category?: Category): void {
  categoryState.value = {
    id: category?.public_id ?? "",
    groupId: category?.group_public_id ?? groups.value[0]?.public_id ?? "",
    name: category?.name ?? "",
  };
  categoryOpen.value = true;
}

function submitCategory(): void {
  if (categoryState.value.name.trim() === "" || categoryState.value.groupId === "") {
    return;
  }
  const body = {
    group_public_id: categoryState.value.groupId,
    name: categoryState.value.name.trim(),
    sort_order: categories.value.filter((entry) => entry.group_public_id === categoryState.value.groupId).length,
  };
  if (categoryState.value.id === "") {
    createCategory.mutate({ budgetId: budgetId.value, body }, { onSuccess: () => (categoryOpen.value = false) });
    return;
  }
  updateCategory.mutate(
    { budgetId: budgetId.value, categoryId: categoryState.value.id, body },
    { onSuccess: () => (categoryOpen.value = false) },
  );
}

function moveGroup(index: number, delta: number): void {
  const target = groups.value[index + delta];
  const current = groups.value[index];
  if (!target || !current) {
    return;
  }
  updateGroup.mutate({ budgetId: budgetId.value, groupId: current.public_id, body: { sort_order: target.sort_order } });
  updateGroup.mutate({ budgetId: budgetId.value, groupId: target.public_id, body: { sort_order: current.sort_order } });
}

function moveCategory(category: Category, delta: number): void {
  const siblings = categories.value.filter((entry) => entry.group_public_id === category.group_public_id);
  const index = siblings.findIndex((entry) => entry.public_id === category.public_id);
  const target = siblings[index + delta];
  if (!target) {
    return;
  }
  updateCategory.mutate({
    budgetId: budgetId.value,
    categoryId: category.public_id,
    body: { sort_order: target.sort_order },
  });
  updateCategory.mutate({
    budgetId: budgetId.value,
    categoryId: target.public_id,
    body: { sort_order: category.sort_order },
  });
}

function groupName(groupId: string): string {
  return groups.value.find((group) => group.public_id === groupId)?.name ?? "";
}
</script>

<template>
  <div class="space-y-6">
    <UCard>
      <template #header>
        <div class="flex items-center justify-between">
          <h2 class="text-highlighted text-sm font-semibold">{{ t("settings.categories") }}</h2>
          <UButton :icon="icons.add" :label="t('settings.addGroup')" size="xs" @click="openGroup()" />
        </div>
      </template>

      <div class="hidden lg:block">
        <UTable :data="groups" :columns="columns" :empty="t('common.empty')">
          <template #name-cell="{ row }">
            <span class="text-highlighted">{{ row.original.name }}</span>
          </template>
          <template #order-cell="{ row }">
            <div class="flex gap-1">
              <UButton
                :icon="icons.up"
                color="neutral"
                variant="ghost"
                size="xs"
                :aria-label="t('settings.orderUp')"
                @click="moveGroup(row.index, -1)" />
              <UButton
                :icon="icons.down"
                color="neutral"
                variant="ghost"
                size="xs"
                :aria-label="t('settings.orderDown')"
                @click="moveGroup(row.index, 1)" />
            </div>
          </template>
          <template #actions-cell="{ row }">
            <div class="flex justify-end gap-1">
              <UButton
                :icon="icons.edit"
                color="neutral"
                variant="ghost"
                size="xs"
                :aria-label="t('common.edit')"
                @click="openGroup(row.original)" />
              <UButton
                :icon="icons.delete"
                color="error"
                variant="ghost"
                size="xs"
                :aria-label="t('common.delete')"
                @click="removeGroup.mutate({ budgetId, groupId: row.original.public_id })" />
            </div>
          </template>
        </UTable>
      </div>
      <div class="lg:hidden">
        <UEmpty v-if="groups.length === 0" :title="t('common.empty')" :icon="icons.empty" variant="naked" />
        <ul v-else class="divide-default divide-y">
          <li v-for="(group, index) in groups" :key="group.public_id">
            <SwipeRow
              :leading-label="t('common.edit')"
              :leading-icon="icons.edit"
              leading-color="neutral"
              :trailing-label="t('common.delete')"
              :trailing-icon="icons.delete"
              trailing-color="error"
              @leading="openGroup(group)"
              @trailing="removeGroup.mutate({ budgetId, groupId: group.public_id })">
              <div class="flex items-center justify-between gap-3 px-4 py-3">
                <span class="text-highlighted min-w-0 truncate text-sm font-medium">{{ group.name }}</span>
                <div class="flex shrink-0 gap-1">
                  <UButton
                    :icon="icons.up"
                    color="neutral"
                    variant="ghost"
                    size="xs"
                    :aria-label="t('settings.orderUp')"
                    @click="moveGroup(index, -1)" />
                  <UButton
                    :icon="icons.down"
                    color="neutral"
                    variant="ghost"
                    size="xs"
                    :aria-label="t('settings.orderDown')"
                    @click="moveGroup(index, 1)" />
                </div>
              </div>
            </SwipeRow>
          </li>
        </ul>
      </div>
    </UCard>

    <UCard>
      <template #header>
        <div class="flex items-center justify-between">
          <h2 class="text-highlighted text-sm font-semibold">{{ t("settings.categoryName") }}</h2>
          <UButton :icon="icons.add" :label="t('settings.addCategory')" size="xs" @click="openCategory()" />
        </div>
      </template>

      <div class="hidden lg:block">
        <UTable :data="categories" :columns="categoryColumns" :empty="t('common.empty')">
          <template #name-cell="{ row }">
            <span class="text-default">{{ row.original.name }}</span>
          </template>
          <template #group-cell="{ row }">
            <span class="text-muted text-xs">{{ groupName(row.original.group_public_id) }}</span>
          </template>
          <template #order-cell="{ row }">
            <div class="flex gap-1">
              <UButton
                :icon="icons.up"
                color="neutral"
                variant="ghost"
                size="xs"
                :aria-label="t('settings.orderUp')"
                @click="moveCategory(row.original, -1)" />
              <UButton
                :icon="icons.down"
                color="neutral"
                variant="ghost"
                size="xs"
                :aria-label="t('settings.orderDown')"
                @click="moveCategory(row.original, 1)" />
            </div>
          </template>
          <template #actions-cell="{ row }">
            <div class="flex justify-end gap-1">
              <UButton
                :icon="icons.edit"
                color="neutral"
                variant="ghost"
                size="xs"
                :aria-label="t('common.edit')"
                @click="openCategory(row.original)" />
              <UButton
                :icon="icons.delete"
                color="error"
                variant="ghost"
                size="xs"
                :aria-label="t('common.delete')"
                @click="removeCategory.mutate({ budgetId, categoryId: row.original.public_id })" />
            </div>
          </template>
        </UTable>
      </div>
      <div class="lg:hidden">
        <UEmpty v-if="categories.length === 0" :title="t('common.empty')" :icon="icons.empty" variant="naked" />
        <ul v-else class="divide-default divide-y">
          <li v-for="item in categories" :key="item.public_id">
            <SwipeRow
              :leading-label="t('common.edit')"
              :leading-icon="icons.edit"
              leading-color="neutral"
              :trailing-label="t('common.delete')"
              :trailing-icon="icons.delete"
              trailing-color="error"
              @leading="openCategory(item)"
              @trailing="removeCategory.mutate({ budgetId, categoryId: item.public_id })">
              <div class="flex items-center justify-between gap-3 px-4 py-3">
                <div class="min-w-0">
                  <p class="text-default truncate text-sm font-medium">{{ item.name }}</p>
                  <p class="text-muted truncate text-xs">{{ groupName(item.group_public_id) }}</p>
                </div>
                <div class="flex shrink-0 gap-1">
                  <UButton
                    :icon="icons.up"
                    color="neutral"
                    variant="ghost"
                    size="xs"
                    :aria-label="t('settings.orderUp')"
                    @click="moveCategory(item, -1)" />
                  <UButton
                    :icon="icons.down"
                    color="neutral"
                    variant="ghost"
                    size="xs"
                    :aria-label="t('settings.orderDown')"
                    @click="moveCategory(item, 1)" />
                </div>
              </div>
            </SwipeRow>
          </li>
        </ul>
      </div>
    </UCard>

    <UModal v-model:open="groupOpen" :title="t('settings.groupName')" :dismissible="false">
      <template #body>
        <UFormField :label="t('settings.groupName')" required>
          <UInput v-model="groupState.name" autofocus class="w-full" />
        </UFormField>
      </template>
      <template #footer>
        <div class="flex w-full justify-end gap-2">
          <UButton color="neutral" variant="ghost" :label="t('common.cancel')" @click="groupOpen = false" />
          <UButton :label="t('common.save')" @click="submitGroup" />
        </div>
      </template>
    </UModal>

    <UModal v-model:open="categoryOpen" :title="t('settings.categoryName')" :dismissible="false">
      <template #body>
        <div class="space-y-4">
          <UFormField :label="t('budget.group')" required>
            <USelectMenu
              v-model="categoryState.groupId"
              :items="groupOptions"
              label-key="label"
              value-key="value"
              class="w-full" />
          </UFormField>
          <UFormField :label="t('settings.categoryName')" required>
            <UInput v-model="categoryState.name" autofocus class="w-full" />
          </UFormField>
        </div>
      </template>
      <template #footer>
        <div class="flex w-full justify-end gap-2">
          <UButton color="neutral" variant="ghost" :label="t('common.cancel')" @click="categoryOpen = false" />
          <UButton :label="t('common.save')" @click="submitCategory" />
        </div>
      </template>
    </UModal>
  </div>
</template>
