<script setup lang="ts">
import { RouterView } from "vue-router";

import PwaReloadPrompt from "@/components/PwaReloadPrompt.vue";
import BaseLayout from "@/layouts/BaseLayout.vue";
</script>

<template>
  <BaseLayout>
    <RouterView />
    <PwaReloadPrompt />
  </BaseLayout>
</template>
