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
  label: z.string(),
  platform: z.enum(["web", "desktop", "mobile", "cli"]),
  scopes: z.array(z.string()),
  created_at: z.string(),
  last_used_at: z.string().nullable(),
  last_ip: z.string(),
  revoked_at: z.string().nullable(),
  rotated_from_id: z.number().nullable(),
});

export const deviceListSchema = z.object({ items: z.array(deviceSchema) });

export const createdDeviceSchema = z.object({ token: z.string(), device: deviceSchema });

export const pairingSchema = z.object({
  public_id: z.string().min(1),
  platform: z.enum(["web", "desktop", "mobile", "cli"]),
  label: z.string(),
  scopes: z.array(z.string()),
  expires_at: z.string(),
  created_at: z.string(),
});

export const pairingListSchema = z.object({ items: z.array(pairingSchema) });

export const pairingCreatedSchema = z.object({
  code: z.string().length(6),
  expires_at: z.string(),
  scopes: z.array(z.string()),
});

export const auditEventSchema = z.object({
  public_id: z.string().min(1),
  action: z.string(),
  target: z.string(),
  actor: z.string(),
  device: z.string(),
  ip: z.string(),
  user_agent: z.string(),
  detail: z.string(),
  created_at: z.string(),
});

export const auditListSchema = z.object({
  items: z.array(auditEventSchema),
  page: z.object({ page: z.number(), per_page: z.number(), total: z.number(), has_next: z.boolean() }),
});

export type Target = z.infer<typeof targetSchema>;
export type Member = z.infer<typeof memberSchema>;
export type Device = z.infer<typeof deviceSchema>;
export type Pairing = z.infer<typeof pairingSchema>;
export type AuditEvent = z.infer<typeof auditEventSchema>;
