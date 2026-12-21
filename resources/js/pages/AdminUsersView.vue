<script setup lang="ts">
import { useToast } from "@nuxt/ui/composables/useToast";
import { computed, ref } from "vue";

import { t } from "@/i18n/id";
import PostLoginLayout from "@/layouts/PostLoginLayout.vue";
import type { AdminUser } from "@/lib/contracts/admin";
import { RequestError } from "@/lib/http";
import { icons } from "@/lib/icons";
import {
  useAdminUsersQuery,
  useCreateAdminUserMutation,
  useSetAdminActiveMutation,
  useSetAdminPasswordMutation,
  useSetAdminRoleMutation,
  useUpdateAdminUserMutation,
} from "@/queries/admin";
import { useMeQuery } from "@/queries/auth";

const toast = useToast();
const me = useMeQuery();
const users = useAdminUsersQuery();
const createUser = useCreateAdminUserMutation();
const updateUser = useUpdateAdminUserMutation();
const setPassword = useSetAdminPasswordMutation();
const setActive = useSetAdminActiveMutation();
const setRole = useSetAdminRoleMutation();

const search = ref("");
const createOpen = ref(false);
const editOpen = ref(false);
const passwordOpen = ref(false);
const error = ref("");
const editing = ref<AdminUser | null>(null);
const passwordTarget = ref<AdminUser | null>(null);
const createForm = ref({ username: "", display_name: "", password: "", locale: "id", is_admin: false });
const editForm = ref({ display_name: "", locale: "id" });
const passwordForm = ref("");

const localeOptions = computed(() => [
  { label: t("admin.localeId"), value: "id" },
  { label: t("admin.localeEn"), value: "en" },
]);
const currentUserId = computed(() => me.data.value?.user.public_id ?? "");
const items = computed(() => users.data.value?.items ?? []);
const filtered = computed(() => {
  const term = search.value.trim().toLowerCase();
  if (term === "") {
    return items.value;
  }
  return items.value.filter((user) =>
    `${user.username} ${user.display_name} ${user.locale}`.toLowerCase().includes(term),
  );
});

function errorText(cause: unknown): string {
  return cause instanceof RequestError ? (cause.problem?.message ?? cause.message) : t("common.error");
}

function openCreate(): void {
  error.value = "";
  createForm.value = { username: "", display_name: "", password: "", locale: "id", is_admin: false };
  createOpen.value = true;
}

function openEdit(user: AdminUser): void {
  error.value = "";
  editing.value = user;
  editForm.value = { display_name: user.display_name, locale: user.locale };
  editOpen.value = true;
}

function openPassword(user: AdminUser): void {
  error.value = "";
  passwordTarget.value = user;
  passwordForm.value = "";
  passwordOpen.value = true;
}

function actionsFor(user: AdminUser) {
  const self = user.public_id === currentUserId.value;
  return [
    [
      { label: t("admin.edit"), icon: icons.edit, onSelect: () => openEdit(user) },
      { label: t("admin.changePassword"), icon: icons.lock, onSelect: () => openPassword(user) },
    ],
    [
      {
        label: user.is_admin ? t("admin.revokeAdmin") : t("admin.makeAdmin"),
        icon: icons.admin,
        disabled: self && user.is_admin,
        onSelect: () => toggleAdmin(user),
      },
      {
        label: user.is_active ? t("admin.deactivate") : t("admin.activate"),
        icon: user.is_active ? icons.hide : icons.show,
        disabled: self && user.is_active,
        onSelect: () => toggleActive(user),
      },
    ],
  ];
}

async function submitCreate(): Promise<void> {
  error.value = "";
  const username = createForm.value.username.trim();
  const displayName = createForm.value.display_name.trim();
  if (username.length < 3 || displayName === "" || createForm.value.password.length < 12) {
    error.value = t("admin.createInvalid");
    return;
  }
  try {
    await createUser.mutateAsync({
      username,
      display_name: displayName,
      password: createForm.value.password,
      locale: createForm.value.locale,
      is_admin: createForm.value.is_admin,
    });
    createOpen.value = false;
    toast.add({ title: t("admin.userCreated"), duration: 3000 });
  } catch (cause) {
    error.value = errorText(cause);
  }
}

async function submitEdit(): Promise<void> {
  if (!editing.value) {
    return;
  }
  error.value = "";
  const displayName = editForm.value.display_name.trim();
  if (displayName === "") {
    error.value = t("admin.nameRequired");
    return;
  }
  try {
    await updateUser.mutateAsync({ publicId: editing.value.public_id, displayName, locale: editForm.value.locale });
    editOpen.value = false;
    toast.add({ title: t("common.saved"), duration: 3000 });
  } catch (cause) {
    error.value = errorText(cause);
  }
}

async function submitPassword(): Promise<void> {
  if (!passwordTarget.value) {
    return;
  }
  error.value = "";
  if (passwordForm.value.length < 12) {
    error.value = t("admin.passwordInvalid");
    return;
  }
  try {
    await setPassword.mutateAsync({ publicId: passwordTarget.value.public_id, password: passwordForm.value });
    passwordOpen.value = false;
    toast.add({ title: t("admin.passwordChanged"), duration: 3000 });
  } catch (cause) {
    error.value = errorText(cause);
  }
}

async function toggleAdmin(user: AdminUser): Promise<void> {
  try {
    await setRole.mutateAsync({ publicId: user.public_id, admin: !user.is_admin });
    toast.add({ title: t("common.saved"), duration: 3000 });
  } catch (cause) {
    toast.add({ title: errorText(cause), color: "error", duration: 5000 });
  }
}

async function toggleActive(user: AdminUser): Promise<void> {
  try {
    await setActive.mutateAsync({ publicId: user.public_id, active: !user.is_active });
    toast.add({ title: t("common.saved"), duration: 3000 });
  } catch (cause) {
    toast.add({ title: errorText(cause), color: "error", duration: 5000 });
  }
}
</script>

<template>
  <PostLoginLayout>
    <header class="flex flex-wrap items-start justify-between gap-3">
      <div class="flex min-w-0 items-start gap-2">
        <UButton to="/admin" :icon="icons.previous" color="neutral" variant="ghost" :aria-label="t('admin.back')" />
        <div class="min-w-0">
          <h1 class="text-highlighted text-xl font-semibold">{{ t("admin.usersTitle") }}</h1>
          <p class="text-muted mt-1 text-sm">{{ t("admin.usersSubtitle") }}</p>
        </div>
      </div>
      <UButton :icon="icons.add" :label="t('admin.addUser')" @click="openCreate" />
    </header>
    <UInput
      v-model="search"
      :icon="icons.search"
      :placeholder="t('admin.search')"
      :aria-label="t('admin.search')"
      class="mt-4 w-full sm:max-w-md" />

    <div class="mt-5">
      <UEmpty
        v-if="!users.isPending.value && filtered.length === 0"
        :title="t('admin.empty')"
        :icon="icons.user"
        variant="naked" />

      <ul v-else class="space-y-2">
        <li v-for="user in filtered" :key="user.public_id">
          <div class="border-default flex flex-wrap items-center justify-between gap-3 rounded-lg border px-4 py-3">
            <div class="flex min-w-0 items-center gap-3">
              <UUser :name="user.display_name" :description="user.username" size="sm" />
            </div>
            <div class="flex shrink-0 items-center gap-2">
              <UBadge v-if="user.is_admin" color="primary" variant="soft" size="sm" :label="t('admin.badgeAdmin')" />
              <UBadge
                :color="user.is_active ? 'success' : 'neutral'"
                variant="soft"
                size="sm"
                :label="user.is_active ? t('admin.badgeActive') : t('admin.badgeInactive')" />
              <UDropdownMenu :items="actionsFor(user)" :content="{ align: 'end' }">
                <UButton
                  :icon="icons.more"
                  color="neutral"
                  variant="ghost"
                  size="sm"
                  :aria-label="t('admin.actionsFor', { name: user.username })" />
              </UDropdownMenu>
            </div>
          </div>
        </li>
      </ul>
    </div>

    <UModal v-model:open="createOpen" :title="t('admin.createTitle')" :dismissible="!createUser.isPending.value">
      <template #body>
        <div class="space-y-4">
          <UAlert v-if="error" color="error" variant="subtle" :title="error" :icon="icons.error" />
          <UFormField :label="t('admin.username')" required>
            <UInput v-model="createForm.username" class="w-full" autocomplete="off" />
          </UFormField>
          <UFormField :label="t('admin.displayName')" required>
            <UInput v-model="createForm.display_name" class="w-full" />
          </UFormField>
          <UFormField :label="t('admin.password')" required :hint="t('admin.passwordHint')">
            <UInput v-model="createForm.password" type="password" autocomplete="new-password" class="w-full" />
          </UFormField>
          <UFormField :label="t('admin.locale')">
            <USelectMenu
              v-model="createForm.locale"
              :items="localeOptions"
              label-key="label"
              value-key="value"
              class="w-full" />
          </UFormField>
          <USwitch v-model="createForm.is_admin" :label="t('admin.isAdmin')" />
        </div>
      </template>
      <template #footer>
        <div class="flex w-full justify-end gap-2">
          <UButton
            color="neutral"
            variant="ghost"
            :label="t('common.cancel')"
            :disabled="createUser.isPending.value"
            @click="createOpen = false" />
          <UButton :label="t('common.save')" :loading="createUser.isPending.value" @click="submitCreate" />
        </div>
      </template>
    </UModal>

    <UModal v-model:open="editOpen" :title="t('admin.editTitle')" :dismissible="!updateUser.isPending.value">
      <template #body>
        <div class="space-y-4">
          <UAlert v-if="error" color="error" variant="subtle" :title="error" :icon="icons.error" />
          <UFormField :label="t('admin.displayName')" required>
            <UInput v-model="editForm.display_name" class="w-full" autofocus />
          </UFormField>
          <UFormField :label="t('admin.locale')">
            <USelectMenu
              v-model="editForm.locale"
              :items="localeOptions"
              label-key="label"
              value-key="value"
              class="w-full" />
          </UFormField>
        </div>
      </template>
      <template #footer>
        <div class="flex w-full justify-end gap-2">
          <UButton
            color="neutral"
            variant="ghost"
            :label="t('common.cancel')"
            :disabled="updateUser.isPending.value"
            @click="editOpen = false" />
          <UButton :label="t('common.save')" :loading="updateUser.isPending.value" @click="submitEdit" />
        </div>
      </template>
    </UModal>

    <UModal v-model:open="passwordOpen" :title="t('admin.passwordTitle')" :dismissible="!setPassword.isPending.value">
      <template #body>
        <div class="space-y-4">
          <UAlert v-if="error" color="error" variant="subtle" :title="error" :icon="icons.error" />
          <p class="text-muted text-sm">{{ passwordTarget?.display_name }} · {{ passwordTarget?.username }}</p>
          <UFormField :label="t('admin.newPassword')" required :hint="t('admin.passwordHint')">
            <UInput v-model="passwordForm" type="password" autocomplete="new-password" class="w-full" autofocus />
          </UFormField>
        </div>
      </template>
      <template #footer>
        <div class="flex w-full justify-end gap-2">
          <UButton
            color="neutral"
            variant="ghost"
            :label="t('common.cancel')"
            :disabled="setPassword.isPending.value"
            @click="passwordOpen = false" />
          <UButton :label="t('admin.passwordSubmit')" :loading="setPassword.isPending.value" @click="submitPassword" />
        </div>
      </template>
    </UModal>
  </PostLoginLayout>
</template>
