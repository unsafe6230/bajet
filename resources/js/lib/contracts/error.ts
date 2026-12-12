import { z } from "zod";

export const problemSchema = z.object({ code: z.string(), message: z.string(), field: z.string().optional() });

export const errorEnvelopeSchema = z.object({ error: problemSchema });

export interface Problem {
  code: string;
  message: string;
  field?: string;
}
