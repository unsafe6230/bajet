import { createRouter, createWebHashHistory, createWebHistory, type RouteRecordRaw } from "vue-router";

import { setupStatusSchema } from "@/lib/contracts/auth";
import { currentMonth } from "@/lib/dates";
import { requestJson } from "@/lib/http";
import { ensureSession, isDesktop } from "@/lib/platform";
import { resetSession, session } from "@/lib/session";

export { currentMonth };

export const routes: RouteRecordRaw[] = [
  { path: "/", redirect: "/budgets" },
  { path: "/budgets", name: "budgets", component: () => import("@/pages/BudgetsView.vue") },
  { path: "/admin", name: "admin", component: () => import("@/pages/AdminView.vue") },
  { path: "/admin/users", name: "admin-users", component: () => import("@/pages/AdminUsersView.vue") },
  { path: "/admin/site", name: "admin-site", component: () => import("@/pages/AdminSiteView.vue") },
  { path: "/login", name: "login", component: () => import("@/pages/LoginView.vue") },
  { path: "/pair", name: "pair", component: () => import("@/pages/PairView.vue") },
  { path: "/setup", name: "setup", component: () => import("@/pages/SetupView.vue") },
  { path: "/budget/:month", name: "budget", component: () => import("@/pages/BudgetView.vue"), props: true },
  { path: "/transactions", name: "transactions", component: () => import("@/pages/TransactionsView.vue") },
  { path: "/reflect", name: "reflect", component: () => import("@/pages/ReflectView.vue") },
  { path: "/accounts", name: "accounts", component: () => import("@/pages/AccountsView.vue") },
  { path: "/import", name: "import", component: () => import("@/pages/ImportView.vue") },
  { path: "/import/:id", name: "import-detail", component: () => import("@/pages/ImportDetailView.vue"), props: true },
  { path: "/settings", redirect: "/settings/preferences" },
  {
    path: "/settings/:tab(members|devices|attachments|activity|backup|preferences)",
    name: "settings",
    component: () => import("@/pages/SettingsView.vue"),
    props: true,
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
