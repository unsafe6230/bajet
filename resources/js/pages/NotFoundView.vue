<script setup lang="ts">
import { t } from "@/i18n/id";
import AppLayout from "@/layouts/AppLayout.vue";
import { currentMonth } from "@/lib/dates";
import { icons } from "@/lib/icons";

const error = { statusCode: 404, statusMessage: t("notFound.title"), message: t("notFound.body") };
</script>

<template>
  <AppLayout :title="t('notFound.title')">
    <div class="p-4">
      <UError :error="error" :icon="icons.error">
        <template #links>
          <UButton :to="`/budget/${currentMonth()}`" :icon="icons.budget" :label="t('notFound.back')" />
        </template>
      </UError>
    </div>
  </AppLayout>
</template>
