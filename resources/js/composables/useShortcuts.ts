import { onMounted, onUnmounted } from "vue";

import { shortcutsEnabled } from "@/lib/preferences";
import { shortcutFor } from "@/lib/shortcuts";

export interface ShortcutHandlers {
  search?: () => void;
  add?: () => void;
  next?: () => void;
  previous?: () => void;
  escape?: () => void;
  palette?: () => void;
}

function isTyping(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) {
    return false;
  }
  return target.isContentEditable || ["INPUT", "TEXTAREA", "SELECT"].includes(target.tagName);
}

function isPalette(event: KeyboardEvent): boolean {
  return (event.metaKey || event.ctrlKey) && event.key.toLowerCase() === "k";
}

function run(id: string, handlers: ShortcutHandlers): void {
  handlers[id as keyof ShortcutHandlers]?.();
}

export function useShortcuts(handlers: ShortcutHandlers): void {
  function onKeydown(event: KeyboardEvent): void {
    if (!shortcutsEnabled()) {
      return;
    }
    if (isPalette(event)) {
      event.preventDefault();
      handlers.palette?.();
      return;
    }
    if (event.metaKey || event.ctrlKey || event.altKey) {
      return;
    }
    if (event.key === "Escape") {
      handlers.escape?.();
      return;
    }
    if (isTyping(event.target)) {
      return;
    }
    const id = shortcutFor(event.key);
    if (id === null) {
      return;
    }
    event.preventDefault();
    run(id, handlers);
  }

  onMounted(() => window.addEventListener("keydown", onKeydown));
  onUnmounted(() => window.removeEventListener("keydown", onKeydown));
}
