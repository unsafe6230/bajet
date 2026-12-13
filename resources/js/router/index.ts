import { createRouter, createWebHistory, type RouteRecordRaw } from "vue-router";

import { setupStatusSchema } from "@/lib/contracts/auth";
import { currentMonth } from "@/lib/dates";
import { requestJson } from "@/lib/http";
import { resetSession, session } from "@/lib/session";

export { currentMonth };

export const routes: RouteRecordRaw[] = [
  { path: "/", redirect: () => `/budget/${currentMonth()}` },
  { path: "/login", name: "login", component: () => import("@/pages/LoginView.vue") },
  { path: "/setup", name: "setup", component: () => import("@/pages/SetupView.vue") },
  { path: "/budget/:month", name: "budget", component: () => import("@/pages/BudgetView.vue"), props: true },
  { path: "/transactions", name: "transactions", component: () => import("@/pages/TransactionsView.vue") },
  { path: "/accounts", name: "accounts", component: () => import("@/pages/AccountsView.vue") },
  { path: "/import", name: "import", component: () => import("@/pages/ImportView.vue") },
  { path: "/import/:id", name: "import-detail", component: () => import("@/pages/ImportDetailView.vue"), props: true },
  {
    path: "/settings/:tab(categories|targets|members|devices|attachments|activity|backup|preferences)",
    name: "settings",
    component: () => import("@/pages/SettingsView.vue"),
    props: true,
  },
  { path: "/404", name: "not-found", component: () => import("@/pages/NotFoundView.vue") },
  { path: "/:pathMatch(.*)*", redirect: "/404" },
];

export const router = createRouter({ history: createWebHistory(), routes });

async function setupRequired(): Promise<boolean> {
  try {
    const status = await requestJson("/api/v1/setup", setupStatusSchema);
    return status.required;
  } catch {
    return false;
  }
}

router.beforeEach(async (to) => {
  if (to.name === "setup") {
    return (await setupRequired()) ? true : { name: "login" };
  }
  if (to.name === "login") {
    if (await setupRequired()) {
      return { name: "setup" };
    }
    return (await session()) ? `/budget/${currentMonth()}` : true;
  }
  if (to.name === "not-found") {
    return true;
  }
  if (await setupRequired()) {
    return { name: "setup" };
  }
  const me = await session();
  return me ? true : { name: "login" };
});

export function signOut(): void {
  resetSession();
}
