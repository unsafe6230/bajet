<script setup lang="ts">
const props = withDefaults(defineProps<{ sticky?: boolean }>(), { sticky: true });
</script>

<template>
  <div
    data-grid-footer
    class="border-default bg-default border-t px-3 py-2"
    :class="props.sticky ? 'sticky bottom-0 left-0 z-20 min-w-full' : ''">
    <slot />
  </div>
</template>
