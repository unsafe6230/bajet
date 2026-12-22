import { z } from "zod";

export const pageSchema = z.object({
  page: z.number(),
  per_page: z.number(),
  total: z.number(),
  has_next: z.boolean(),
});

export const accountSchema = z.object({
  public_id: z.string().min(1),
  name: z.string(),
  kind: z.enum([
    "checking",
    "savings",
    "cash",
    "e_wallet",
    "credit_card",
    "line_of_credit",
    "mortgage",
    "auto_loan",
    "student_loan",
    "personal_loan",
    "medical_debt",
    "other_debt",
    "asset",
    "liability",
    "loan",
    "tracking",
  ]),
  opening_balance: z.string(),
  balance: z.string(),
  is_on_budget: z.boolean(),
  is_closed: z.boolean(),
  sort_order: z.number(),
});

export const accountListSchema = z.object({ items: z.array(accountSchema), page: pageSchema });

export const categoryGroupSchema = z.object({
  public_id: z.string().min(1),
  name: z.string(),
  sort_order: z.number(),
  is_hidden: z.boolean(),
  is_locked: z.boolean(),
});

export const categorySchema = z.object({
  public_id: z.string().min(1),
  group_public_id: z.string().min(1),
  group_name: z.string(),
  name: z.string(),
  sort_order: z.number(),
  is_hidden: z.boolean(),
});

export const categoryListSchema = z.object({
  items: z.array(categorySchema),
  groups: z.array(categoryGroupSchema),
  page: pageSchema,
});

export const categoryGroupListSchema = z.object({ items: z.array(categoryGroupSchema), page: pageSchema });

export const payeeSchema = z.object({
  public_id: z.string().min(1),
  name: z.string(),
  last_category_public_id: z.string().nullable(),
  ignored: z.boolean(),
});

export const payeeListSchema = z.object({ items: z.array(payeeSchema), page: pageSchema });

export const splitSchema = z.object({
  category_public_id: z.string().min(1),
  amount: z.string(),
  memo: z.string().optional(),
});

export const transactionSchema = z.object({
  public_id: z.string().min(1),
  account_public_id: z.string().min(1),
  payee_public_id: z.string().nullable(),
  category_public_id: z.string().nullable(),
  occurred_on: z.string(),
  amount: z.string(),
  memo: z.string(),
  state: z.enum(["uncleared", "cleared", "reconciled"]),
  source: z.enum(["manual", "import", "scheduled", "adjustment"]),
  transfer_group_id: z.string().nullable(),
  balance_after: z.string(),
  splits: z.array(splitSchema).optional(),
});

export const transactionListSchema = z.object({ items: z.array(transactionSchema), page: pageSchema });

export const transferResultSchema = z.object({ items: z.array(transactionSchema) });

export const reconciliationSchema = z.object({
  public_id: z.string().min(1),
  reconciled_on: z.string(),
  statement_balance: z.string(),
  adjustment_transaction_id: z.string().nullable(),
  created_at: z.string(),
});

export type Account = z.infer<typeof accountSchema>;
export type Category = z.infer<typeof categorySchema>;
export type CategoryGroup = z.infer<typeof categoryGroupSchema>;
export type CategoryList = z.infer<typeof categoryListSchema>;
export type CategoryGroupList = z.infer<typeof categoryGroupListSchema>;
export type Payee = z.infer<typeof payeeSchema>;
export type Transaction = z.infer<typeof transactionSchema>;
export type TransactionList = z.infer<typeof transactionListSchema>;
export type TransferResult = z.infer<typeof transferResultSchema>;
export type Split = z.infer<typeof splitSchema>;
export type Page = z.infer<typeof pageSchema>;
