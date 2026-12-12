<script setup lang="ts">
import UApp from "@nuxt/ui/components/App.vue";
import { id as uiLocale } from "@nuxt/ui/locale";

import { t } from "@/i18n/id";
</script>

<template>
  <UApp :locale="uiLocale">
    <a
      href="#main-content"
      class="bg-primary text-inverted sr-only rounded-md px-3 py-2 text-sm focus:not-sr-only focus:absolute focus:top-2 focus:left-2 focus:z-50">
      {{ t("nav.skip") }}
    </a>
    <main id="main-content"><slot /></main>
  </UApp>
</template>
