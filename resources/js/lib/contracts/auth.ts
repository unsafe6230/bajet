import { z } from "zod";

import { userSchema } from "./me";

export const setupStatusSchema = z.object({ required: z.boolean() });

export const setupRequestShape = z.object({
  username: z.string().min(3).max(32),
  display_name: z.string().min(1).max(80),
  password: z.string().min(12).max(200),
  budget_name: z.string().min(1).max(80),
});

export const budgetSummarySchema = z.object({
  public_id: z.string().min(1),
  name: z.string().min(1),
  currency: z.string(),
  timezone: z.string(),
  first_month: z.string(),
  role: z.enum(["owner", "member"]),
});

export const setupResultSchema = z.object({ user: userSchema, budget: budgetSummarySchema });

export const loginResponseSchema = z.object({ user: userSchema, token: z.string().optional() });

export type SetupStatus = z.infer<typeof setupStatusSchema>;
export type LoginResponse = z.infer<typeof loginResponseSchema>;
export type SetupResult = z.infer<typeof setupResultSchema>;
