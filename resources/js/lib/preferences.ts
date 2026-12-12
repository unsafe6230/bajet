import { ref, watch } from "vue";

export type Theme = "system" | "light" | "dark";

export interface Preferences {
  shortcuts: boolean;
  theme: Theme;
}

const storageKey = "bajet.preferences";

const defaults: Preferences = { shortcuts: true, theme: "system" };

function read(): Preferences {
  if (typeof localStorage === "undefined") {
    return defaults;
  }
  try {
    const parsed: unknown = JSON.parse(localStorage.getItem(storageKey) ?? "{}");
    if (typeof parsed !== "object" || parsed === null) {
      return defaults;
    }
    const record = parsed as Record<string, unknown>;
    return {
      shortcuts: typeof record.shortcuts === "boolean" ? record.shortcuts : defaults.shortcuts,
      theme: record.theme === "light" || record.theme === "dark" ? record.theme : "system",
    };
  } catch {
    return defaults;
  }
}

export const preferences = ref<Preferences>(read());

export function savePreferences(next: Preferences): void {
  preferences.value = next;
  if (typeof localStorage !== "undefined") {
    localStorage.setItem(storageKey, JSON.stringify(next));
  }
}

function applyTheme(theme: Theme): void {
  if (typeof document === "undefined") {
    return;
  }
  const dark = theme === "dark" || (theme === "system" && window.matchMedia("(prefers-color-scheme: dark)").matches);
  document.documentElement.classList.toggle("dark", dark);
}

watch(preferences, (value) => applyTheme(value.theme), { immediate: true, deep: true });

export function shortcutsEnabled(): boolean {
  return preferences.value.shortcuts;
}
