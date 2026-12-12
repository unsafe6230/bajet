import { z } from "zod";

export const userSchema = z.object({
  public_id: z.string().min(1),
  username: z.string().min(1),
  display_name: z.string().min(1),
});

export const meSchema = z.object({ user: userSchema });

export type Me = z.infer<typeof meSchema>;
export type User = z.infer<typeof userSchema>;
