<script setup lang="ts">
import { t } from "@/i18n/id";
import AppLayout from "@/layouts/AppLayout.vue";
import { icons } from "@/lib/icons";
</script>

<template>
  <AppLayout :title="t('import.title')">
    <div class="p-4">
      <UCard>
        <UEmpty :icon="icons.import" :title="t('import.empty')" :description="t('import.disabled')">
          <template #actions>
            <UButton :icon="icons.import" :label="t('import.upload')" disabled />
          </template>
        </UEmpty>
      </UCard>
    </div>
  </AppLayout>
</template>
