import { z } from "zod";

export const healthSchema = z.object({ status: z.literal("ok"), version: z.string().min(1) });

export const readySchema = z.object({
  status: z.enum(["ready", "unavailable"]),
  checks: z.object({ database: z.enum(["ok", "error"]), sessions: z.enum(["ok", "error"]) }),
});

export type Health = z.infer<typeof healthSchema>;
export type Ready = z.infer<typeof readySchema>;
