import { createRouter, createWebHistory, type RouteRecordRaw } from "vue-router";

import { setupStatusSchema } from "@/lib/contracts/auth";
import { requestJson } from "@/lib/http";
import { resetSession, session } from "@/lib/session";

export function currentMonth(now: Date = new Date()): string {
  const month = `${now.getMonth() + 1}`.padStart(2, "0");
  return `${now.getFullYear()}-${month}`;
}

export const routes: RouteRecordRaw[] = [
  { path: "/", redirect: () => `/budget/${currentMonth()}` },
  { path: "/login", name: "login", component: () => import("@/pages/LoginView.tsx") },
  { path: "/setup", name: "setup", component: () => import("@/pages/SetupView.tsx") },
  { path: "/budget/:month", name: "budget", component: () => import("@/pages/BudgetView.tsx"), props: true },
  { path: "/404", name: "not-found", component: () => import("@/pages/NotFoundView.tsx") },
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
  if (to.name === "budget") {
    if (await setupRequired()) {
      return { name: "setup" };
    }
    const me = await session();
    return me ? true : { name: "login" };
  }
  return true;
});

export function signOut(): void {
  resetSession();
}
