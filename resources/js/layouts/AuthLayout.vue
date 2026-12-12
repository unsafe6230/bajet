<script setup lang="ts">
import { t } from "@/i18n/id";

defineProps<{ title?: string; subtitle?: string }>();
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
          <h1 v-if="title" class="text-highlighted text-2xl font-semibold tracking-tight">{{ title }}</h1>
          <p v-if="subtitle" class="text-muted mt-1.5 text-sm">{{ subtitle }}</p>
        </div>
      </template>
      <slot />
      <template #footer>
        <p class="text-muted text-center text-xs">{{ t("app.name") }}</p>
      </template>
    </UCard>
  </UContainer>
</template>
