import { createRouter, createWebHistory, type RouteRecordRaw } from "vue-router";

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
