import { z } from "zod";

export const adminUserSchema = z.object({
  public_id: z.string().min(1),
  username: z.string().min(1),
  display_name: z.string().min(1),
  locale: z.string(),
  is_admin: z.boolean(),
  is_active: z.boolean(),
  created_at: z.string(),
});

export const adminUserListSchema = z.object({ items: z.array(adminUserSchema) });

export type AdminUser = z.infer<typeof adminUserSchema>;
