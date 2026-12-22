<script setup lang="ts">
import { t } from "@/i18n/id";
import type { CalendarEvent } from "@/lib/calendar";
import { icons } from "@/lib/icons";

const props = withDefaults(defineProps<{ event: CalendarEvent; showAmount?: boolean }>(), { showAmount: false });
const emit = defineEmits<{ select: [] }>();
</script>

<template>
  <UButton
    color="neutral"
    variant="subtle"
    size="xs"
    block
    class="min-w-0 justify-start gap-1 truncate px-1.5 text-left"
    :class="props.event.kind === 'reminder' ? 'text-primary' : 'text-highlighted'"
    :icon="props.event.kind === 'reminder' ? icons.reminder : icons.transactions"
    :label="props.showAmount ? `${props.event.title} · ${props.event.amount}` : props.event.title"
    :aria-label="`${props.event.kind === 'reminder' ? t('calendar.reminder') : t('calendar.schedule')}: ${props.event.title}`"
    @click.stop="emit('select')" />
</template>
