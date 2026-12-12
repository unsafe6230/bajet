import { z } from "zod";

export const targetSchema = z.object({
  category_id: z.string().min(1),
  cadence: z.enum(["weekly", "monthly", "yearly", "custom", "by_date"]),
  behavior: z.enum(["set_aside", "refill", "have_balance"]),
  amount_minor: z.string(),
  due_day: z.number().nullable(),
  due_month: z.number().nullable(),
  due_date: z.string().nullable(),
  repeat_months: z.number().nullable(),
  start_month: z.string().nullable(),
  end_month: z.string().nullable(),
});

export const targetListSchema = z.object({ items: z.array(targetSchema) });

export const memberSchema = z.object({
  user_public_id: z.string().min(1),
  username: z.string(),
  display_name: z.string(),
  role: z.enum(["owner", "member"]),
});

export const memberListSchema = z.object({ items: z.array(memberSchema) });

export const deviceSchema = z.object({
  public_id: z.string().min(1),
  name: z.string(),
  platform: z.string(),
  scopes: z.array(z.string()),
  created_at: z.string(),
  last_used_at: z.string().nullable(),
  revoked_at: z.string().nullable(),
});

export const deviceListSchema = z.object({ items: z.array(deviceSchema) });

export const createdDeviceSchema = z.object({ token: z.string(), device: deviceSchema });

export type Target = z.infer<typeof targetSchema>;
export type Member = z.infer<typeof memberSchema>;
export type Device = z.infer<typeof deviceSchema>;
