import { z } from "zod";

import { userSchema } from "./me";

export const claimResponseSchema = z.object({
  token: z.string().min(1),
  user: userSchema,
  budget: z.object({ public_id: z.string().min(1), name: z.string().min(1) }),
  scopes: z.array(z.string()),
});

export type ClaimResponse = z.infer<typeof claimResponseSchema>;
