import { z } from "zod";

export const userSchema = z.object({
  public_id: z.string().min(1),
  username: z.string().min(1),
  display_name: z.string().min(1),
  locale: z.string().optional(),
  is_admin: z.boolean().optional(),
});

export const meSchema = z.object({ user: userSchema, default_budget_public_id: z.string().nullable() });

export type Me = z.infer<typeof meSchema>;
export type User = z.infer<typeof userSchema>;
