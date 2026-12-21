<script setup lang="ts">
import { computed, ref, watch } from "vue";

import { t } from "@/i18n/id";
import PostLoginLayout from "@/layouts/PostLoginLayout.vue";
import { icons } from "@/lib/icons";

type AdminLayout = "grid" | "list" | "table";

const layoutKey = "bajet.adminLayout";

const search = ref("");
const layout = ref<AdminLayout>(readLayout());

const pages = computed(() => [
  {
    id: "users",
    title: t("admin.pageUsers"),
    description: t("admin.pageUsersDesc"),
    icon: icons.user,
    to: "/admin/users",
  },
  {
    id: "site",
    title: t("admin.pageSite"),
    description: t("admin.pageSiteDesc"),
    icon: icons.settings,
    to: "/admin/site",
  },
]);

const filtered = computed(() => {
  const term = search.value.trim().toLowerCase();
  if (term === "") {
    return pages.value;
  }
  return pages.value.filter((page) => `${page.title} ${page.description}`.toLowerCase().includes(term));
});

const columns = computed(() => [
  { id: "title", header: t("admin.columnPage"), accessorKey: "title" },
  { id: "description", header: t("admin.columnDescription"), accessorKey: "description" },
  { id: "actions", header: "" },
]);

const layoutItems = computed(() => [
  { value: "grid" as const, icon: icons.grid, label: t("admin.layoutGrid") },
  { value: "list" as const, icon: icons.list, label: t("admin.layoutList") },
  { value: "table" as const, icon: icons.table, label: t("admin.layoutTable") },
]);

function readLayout(): AdminLayout {
  if (typeof localStorage === "undefined") {
    return "grid";
  }
  const stored = localStorage.getItem(layoutKey);
  return stored === "list" || stored === "table" || stored === "grid" ? stored : "grid";
}

watch(layout, (value) => {
  if (typeof localStorage !== "undefined") {
    localStorage.setItem(layoutKey, value);
  }
});
</script>

<template>
  <PostLoginLayout>
    <div class="min-w-0">
      <h1 class="text-highlighted text-xl font-semibold">{{ t("admin.title") }}</h1>
      <p class="text-muted mt-1 text-sm">{{ t("admin.subtitle") }}</p>
    </div>

    <div class="mt-4 flex flex-wrap items-center justify-between gap-2">
      <UInput
        v-model="search"
        :icon="icons.search"
        :placeholder="t('admin.searchPages')"
        :aria-label="t('admin.searchPages')"
        class="w-full sm:max-w-md" />
      <UFieldGroup :aria-label="t('admin.layout')">
        <UButton
          v-for="entry in layoutItems"
          :key="entry.value"
          :icon="entry.icon"
          color="neutral"
          :variant="layout === entry.value ? 'soft' : 'outline'"
          :aria-label="entry.label"
          :aria-pressed="layout === entry.value"
          @click="layout = entry.value" />
      </UFieldGroup>
    </div>

    <UEmpty v-if="filtered.length === 0" :title="t('admin.noPages')" :icon="icons.admin" variant="naked" class="mt-8" />

    <div v-else-if="layout === 'grid'" class="mt-5 grid gap-3 sm:grid-cols-2">
      <UButton
        v-for="page in filtered"
        :key="page.id"
        color="neutral"
        variant="outline"
        block
        class="h-full flex-col items-start gap-3 p-4 text-left"
        :aria-label="t('admin.openPage', { name: page.title })"
        :to="page.to">
        <span class="bg-elevated text-primary flex size-10 shrink-0 items-center justify-center rounded-lg">
          <UIcon :name="page.icon" class="size-5" />
        </span>
        <span class="min-w-0">
          <span class="text-highlighted block text-sm font-semibold">{{ page.title }}</span>
          <span class="text-muted mt-1 block text-xs">{{ page.description }}</span>
        </span>
      </UButton>
    </div>

    <ul v-else-if="layout === 'list'" class="mt-5 space-y-2">
      <li v-for="page in filtered" :key="page.id">
        <UButton
          color="neutral"
          variant="outline"
          block
          class="w-full justify-between gap-3 px-4 py-3 text-left"
          :aria-label="t('admin.openPage', { name: page.title })"
          :to="page.to">
          <span class="flex min-w-0 items-center gap-3">
            <span class="bg-elevated text-primary flex size-10 shrink-0 items-center justify-center rounded-lg">
              <UIcon :name="page.icon" class="size-5" />
            </span>
            <span class="min-w-0">
              <span class="text-highlighted block truncate text-sm font-semibold">{{ page.title }}</span>
              <span class="text-muted block truncate text-xs">{{ page.description }}</span>
            </span>
          </span>
          <UIcon :name="icons.next" class="text-muted size-4 shrink-0" />
        </UButton>
      </li>
    </ul>

    <UTable v-else :data="filtered" :columns="columns" class="mt-5">
      <template #title-cell="{ row }">
        <span class="text-highlighted flex items-center gap-2 font-medium">
          <UIcon :name="row.original.icon" class="text-primary size-4" />
          {{ row.original.title }}
        </span>
      </template>
      <template #description-cell="{ row }">
        <span class="text-muted text-sm">{{ row.original.description }}</span>
      </template>
      <template #actions-cell="{ row }">
        <div class="flex justify-end">
          <UButton
            size="xs"
            color="neutral"
            variant="soft"
            :label="t('budgets.openAction')"
            :aria-label="t('admin.openPage', { name: row.original.title })"
            :to="row.original.to" />
        </div>
      </template>
    </UTable>
  </PostLoginLayout>
</template>
