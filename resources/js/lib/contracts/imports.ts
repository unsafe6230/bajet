import { z } from "zod";

import { pageSchema } from "@/lib/contracts/ledger";

export const importStatusSchema = z.enum(["parsing", "needs_review", "committed", "failed"]);
export const importRowStatusSchema = z.enum(["pending", "accepted", "skipped"]);

export const importCountsSchema = z.object({
  pending: z.number(),
  accepted: z.number(),
  skipped: z.number(),
  duplicates: z.number(),
  null_balance: z.number(),
  total: z.number(),
});

export const importSchema = z.object({
  public_id: z.string().min(1),
  account_public_id: z.string().nullable(),
  account_name: z.string().nullable(),
  bank: z.string().nullable(),
  account_number: z.string().nullable(),
  status: importStatusSchema,
  error_code: z.string().nullable(),
  error_detail: z.string().nullable(),
  password_used: z.boolean(),
  period_start: z.string().nullable(),
  period_end: z.string().nullable(),
  opening: z.string().nullable(),
  closing: z.string().nullable(),
  computed_closing: z.string().nullable(),
  difference: z.string().nullable(),
  row_count: z.number(),
  counts: importCountsSchema,
  created_at: z.string(),
  updated_at: z.string(),
});

export const importListSchema = z.object({ items: z.array(importSchema), page: pageSchema });

export const importRowSchema = z.object({
  line_no: z.number(),
  posted_at: z.string(),
  payee: z.string(),
  description: z.string(),
  amount: z.string(),
  balance_after: z.string().nullable(),
  suggested_category_id: z.string().nullable(),
  category_id: z.string().nullable(),
  status: importRowStatusSchema,
  duplicate_of_transaction_id: z.string().nullable(),
  duplicate_posted_at: z.string().nullable(),
  duplicate_amount: z.string().nullable(),
  transaction_id: z.string().nullable(),
});

export const importRowListSchema = z.object({ items: z.array(importRowSchema), page: pageSchema });

export const importUploadSchema = z.object({ id: z.string().min(1), status: importStatusSchema });

export const importCommitResultSchema = z.object({ imported: z.number(), skipped: z.number(), duplicates: z.number() });

export const attachmentSchema = z.object({
  public_id: z.string().min(1),
  filename: z.string(),
  content_type: z.string(),
  byte_size: z.number(),
  sha256: z.string(),
  created_at: z.string(),
});

export const attachmentListSchema = z.object({ items: z.array(attachmentSchema), page: pageSchema });

export type ImportStatus = z.infer<typeof importStatusSchema>;
export type ImportRowStatus = z.infer<typeof importRowStatusSchema>;
export type ImportRecord = z.infer<typeof importSchema>;
export type ImportRow = z.infer<typeof importRowSchema>;
export type ImportPage = z.infer<typeof importListSchema>;
export type ImportRowPage = z.infer<typeof importRowListSchema>;
export type ImportCommitResult = z.infer<typeof importCommitResultSchema>;
export type Attachment = z.infer<typeof attachmentSchema>;
export type AttachmentPage = z.infer<typeof attachmentListSchema>;
