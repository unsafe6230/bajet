import { createRouter, createWebHashHistory, type RouteRecordRaw } from "vue-router";

import { activeBudgetId } from "@/lib/activeBudget";
import { setupStatusSchema } from "@/lib/contracts/auth";
import { currentMonth } from "@/lib/dates";
import { requestJson } from "@/lib/http";
import { ensureSession, isDesktop } from "@/lib/platform";
import { resetSession, session } from "@/lib/session";

export { currentMonth };

function legacyBudgetPath(suffix: string): string {
  const id = activeBudgetId();
  return id === "" ? "/" : `/${id}${suffix}`;
}

export const routes: RouteRecordRaw[] = [
  { path: "/", name: "budgets", component: () => import("@/pages/BudgetsView.vue") },
  { path: "/budgets", redirect: "/" },
  { path: "/admin", name: "admin", component: () => import("@/pages/AdminView.vue") },
  { path: "/admin/users", name: "admin-users", component: () => import("@/pages/AdminUsersView.vue") },
  { path: "/admin/site", name: "admin-site", component: () => import("@/pages/AdminSiteView.vue") },
  { path: "/login", name: "login", component: () => import("@/pages/LoginView.vue") },
  { path: "/register", name: "register", component: () => import("@/pages/RegisterView.vue") },
  { path: "/pair", name: "pair", component: () => import("@/pages/PairView.vue") },
  { path: "/setup", name: "setup", component: () => import("@/pages/SetupView.vue") },
  { path: "/:budgetId/budget/:month", name: "budget", component: () => import("@/pages/BudgetView.vue"), props: true },
  { path: "/:budgetId/transactions", name: "transactions", component: () => import("@/pages/TransactionsView.vue") },
  { path: "/:budgetId/calendar", name: "calendar", component: () => import("@/pages/CalendarView.vue") },
  { path: "/:budgetId/reflect", name: "reflect", component: () => import("@/pages/ReflectView.vue") },
  { path: "/:budgetId/accounts", name: "accounts", component: () => import("@/pages/AccountsView.vue") },
  { path: "/:budgetId/import", name: "import", component: () => import("@/pages/ImportView.vue") },
  {
    path: "/:budgetId/import/:id",
    name: "import-detail",
    component: () => import("@/pages/ImportDetailView.vue"),
    props: true,
  },
  { path: "/:budgetId/settings", redirect: (to) => `/${String(to.params.budgetId)}/settings/preferences` },
  {
    path: "/:budgetId/settings/:tab(members|devices|attachments|activity|backup|preferences)",
    name: "settings",
    component: () => import("@/pages/SettingsView.vue"),
    props: true,
  },
  { path: "/budget/:month", redirect: (to) => legacyBudgetPath(`/budget/${String(to.params.month)}`) },
  { path: "/transactions", redirect: () => legacyBudgetPath("/transactions") },
  { path: "/calendar", redirect: () => legacyBudgetPath("/calendar") },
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

// Hash history works identically on web, embedded binary, custom protocol, and
// static file hosts: every client route lives after #/ and needs no fallback.
export const router = createRouter({ history: createWebHashHistory("/"), routes });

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
  if (to.name === "login" || to.name === "register") {
    if (isDesktop()) {
      return "/";
    }
    if (await setupRequired()) {
      return { name: "setup" };
    }
    return (await session()) ? "/" : true;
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
      return "/";
    }
    return true;
  }
  return isDesktop() ? { name: "pair" } : { name: "login" };
});

export function signOut(): void {
  resetSession();
}
