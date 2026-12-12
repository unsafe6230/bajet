<script setup lang="ts">
defineProps<{ title?: string; subtitle?: string }>();
</script>

<template>
  <main id="main-content" class="bg-default text-default flex min-h-dvh items-center justify-center px-5 py-8">
    <section class="w-full max-w-md">
      <header class="mb-6 text-center">
        <span class="bg-primary text-inverted mb-4 inline-grid size-11 place-items-center rounded-xl text-sm font-bold">
          B
        </span>
        <h1 v-if="title" class="text-highlighted text-2xl font-semibold tracking-tight">{{ title }}</h1>
        <p v-if="subtitle" class="text-muted mt-1.5 text-sm">{{ subtitle }}</p>
      </header>
      <slot />
    </section>
  </main>
</template>
