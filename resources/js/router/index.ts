import { createRouter, createWebHashHistory, createWebHistory, type RouteRecordRaw } from "vue-router";

import { activeBudgetId } from "@/lib/activeBudget";
import { setupStatusSchema } from "@/lib/contracts/auth";
import { currentMonth } from "@/lib/dates";
import { requestJson } from "@/lib/http";
import { ensureSession, isDesktop } from "@/lib/platform";
import { resetSession, session } from "@/lib/session";

export { currentMonth };

function legacyBudgetPath(suffix: string): string {
  const id = activeBudgetId();
  return id === "" ? "/budgets" : `/budgets/${id}${suffix}`;
}

export const routes: RouteRecordRaw[] = [
  { path: "/", redirect: "/budgets" },
  { path: "/budgets", name: "budgets", component: () => import("@/pages/BudgetsView.vue") },
  { path: "/admin", name: "admin", component: () => import("@/pages/AdminView.vue") },
  { path: "/admin/users", name: "admin-users", component: () => import("@/pages/AdminUsersView.vue") },
  { path: "/admin/site", name: "admin-site", component: () => import("@/pages/AdminSiteView.vue") },
  { path: "/login", name: "login", component: () => import("@/pages/LoginView.vue") },
  { path: "/pair", name: "pair", component: () => import("@/pages/PairView.vue") },
  { path: "/setup", name: "setup", component: () => import("@/pages/SetupView.vue") },
  {
    path: "/budgets/:budgetId/budget/:month",
    name: "budget",
    component: () => import("@/pages/BudgetView.vue"),
    props: true,
  },
  {
    path: "/budgets/:budgetId/transactions",
    name: "transactions",
    component: () => import("@/pages/TransactionsView.vue"),
  },
  { path: "/budgets/:budgetId/reflect", name: "reflect", component: () => import("@/pages/ReflectView.vue") },
  { path: "/budgets/:budgetId/accounts", name: "accounts", component: () => import("@/pages/AccountsView.vue") },
  { path: "/budgets/:budgetId/import", name: "import", component: () => import("@/pages/ImportView.vue") },
  {
    path: "/budgets/:budgetId/import/:id",
    name: "import-detail",
    component: () => import("@/pages/ImportDetailView.vue"),
    props: true,
  },
  {
    path: "/budgets/:budgetId/settings",
    redirect: (to) => `/budgets/${String(to.params.budgetId)}/settings/preferences`,
  },
  {
    path: "/budgets/:budgetId/settings/:tab(members|devices|attachments|activity|backup|preferences)",
    name: "settings",
    component: () => import("@/pages/SettingsView.vue"),
    props: true,
  },
  { path: "/budget/:month", redirect: (to) => legacyBudgetPath(`/budget/${String(to.params.month)}`) },
  { path: "/transactions", redirect: () => legacyBudgetPath("/transactions") },
  { path: "/reflect", redirect: () => legacyBudgetPath("/reflect") },
  { path: "/accounts", redirect: () => legacyBudgetPath("/accounts") },
  { path: "/import", redirect: () => legacyBudgetPath("/import") },
  { path: "/import/:id", redirect: (to) => legacyBudgetPath(`/import/${String(to.params.id)}`) },
  { path: "/settings", redirect: () => legacyBudgetPath("/settings/preferences") },
  {
    path: "/settings/:tab(members|devices|attachments|activity|backup|preferences)",
    redirect: (to) => legacyBudgetPath(`/settings/${String(to.params.tab)}`),
  },
  { path: "/404", name: "not-found", component: () => import("@/pages/NotFoundView.vue") },
  { path: "/:pathMatch(.*)*", redirect: "/404" },
];

// One place decides the history mode: the desktop shell loads the SPA from a
// custom protocol where path history cannot resolve, web keeps clean URLs.
export const router = createRouter({ history: isDesktop() ? createWebHashHistory() : createWebHistory(), routes });

async function setupRequired(): Promise<boolean> {
  try {
    const status = await requestJson("/api/v1/setup", setupStatusSchema);
    return status.required;
  } catch {
    return false;
  }
}

router.beforeEach(async (to) => {
  if (to.name === "pair") {
    return true;
  }
  if (isDesktop() && (await ensureSession()) === null) {
    return { name: "pair" };
  }
  if (to.name === "setup") {
    return (await setupRequired()) ? true : { name: "login" };
  }
  if (to.name === "login") {
    if (isDesktop()) {
      return "/budgets";
    }
    if (await setupRequired()) {
      return { name: "setup" };
    }
    return (await session()) ? "/budgets" : true;
  }
  if (to.name === "not-found") {
    return true;
  }
  if (await setupRequired()) {
    return { name: "setup" };
  }
  const me = await session();
  if (me) {
    if (to.path.startsWith("/admin") && !me.user.is_admin) {
      return "/budgets";
    }
    return true;
  }
  return isDesktop() ? { name: "pair" } : { name: "login" };
});

export function signOut(): void {
  resetSession();
}
