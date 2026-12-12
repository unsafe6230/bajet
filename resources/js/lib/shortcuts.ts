import type { MessageKey } from "@/i18n/id";

export interface ShortcutDefinition {
  id: string;
  key: string;
  labelKey: MessageKey;
}

export const shortcutDefinitions: readonly ShortcutDefinition[] = [
  { id: "search", key: "/", labelKey: "shortcut.search" },
  { id: "add", key: "n", labelKey: "shortcut.add" },
  { id: "next", key: "j", labelKey: "shortcut.next" },
  { id: "previous", key: "k", labelKey: "shortcut.previous" },
  { id: "palette", key: "cmd+k", labelKey: "shortcut.palette" },
  { id: "escape", key: "Esc", labelKey: "shortcut.escape" },
];

export function shortcutLabel(id: string): string {
  return shortcutDefinitions.find((entry) => entry.id === id)?.key ?? "";
}

/** Maps a keydown to a shortcut id, or null when the key owns no shortcut. */
export function shortcutFor(key: string): string | null {
  if (key === "Escape") {
    return "escape";
  }
  const match = shortcutDefinitions.find((entry) => entry.key === key);
  return match?.id ?? null;
}
