export type Page = { page: number; per_page: number; total: number; has_next: boolean };

export type ClaimResponse = {
  token: string;
  user: { public_id: string; username: string; display_name: string };
  budget: { public_id: string; name: string };
  scopes: string[];
  device?: {
    public_id: string;
    name: string;
    label: string;
    platform: string;
    scopes: string[];
  };
};

export type MonthTarget = {
  cadence: string;
  behavior: string;
  amount_minor: string;
  underfunded_minor: string;
  due_day: number | null;
  due_month: number | null;
  due_date: string | null;
  repeat_months: number | null;
  start_month: string | null;
  end_month: string | null;
  snoozed: boolean;
};

export type MonthCategory = {
  id: string;
  name: string;
  assigned_minor: string;
  activity_minor: string;
  available_minor: string;
  target: MonthTarget | null;
  is_hidden: boolean;
};

export type MonthGroup = {
  id: string;
  name: string;
  sort_order: number;
  categories: MonthCategory[];
};

export type MonthView = {
  month: string;
  rta_minor: string;
  income_minor: string;
  assigned_minor: string;
  activity_minor: string;
  overspend_minor: string;
  groups: MonthGroup[];
  credit_accounts: Array<{ account_id: string; name: string; balance_minor: string }>;
};

export type Account = {
  public_id: string;
  name: string;
  kind: string;
  opening_balance: string;
  balance: string;
  is_on_budget: boolean;
  is_closed: boolean;
};

export type Category = {
  public_id: string;
  group_public_id: string;
  group_name: string;
  name: string;
  sort_order: number;
  is_hidden: boolean;
};

export type CategoryList = { items: Category[]; groups: Array<{ public_id: string; name: string }>; page: Page };

export type Payee = {
  public_id: string;
  name: string;
  last_category_public_id: string | null;
  ignored: boolean;
};

export type Transaction = {
  public_id: string;
  account_public_id: string;
  payee_public_id: string | null;
  category_public_id: string | null;
  occurred_on: string;
  amount: string;
  memo: string;
  state: 'uncleared' | 'cleared' | 'reconciled';
  source: 'manual' | 'import' | 'scheduled' | 'adjustment';
  transfer_group_id: string | null;
  balance_after: string;
};

export type TransactionList = { items: Transaction[]; page: Page };

export type ImportStatus = 'parsing' | 'needs_review' | 'committed' | 'failed';

export type ImportCounts = {
  pending: number;
  accepted: number;
  skipped: number;
  duplicates: number;
  null_balance: number;
  total: number;
};

export type ImportSummary = {
  public_id: string;
  account_public_id: string | null;
  account_name: string | null;
  bank: string | null;
  account_number: string | null;
  status: ImportStatus;
  error_code: string | null;
  error_detail: string | null;
  password_used: boolean;
  period_start: string | null;
  period_end: string | null;
  opening: string | null;
  closing: string | null;
  computed_closing: string | null;
  difference: string | null;
  row_count: number;
  counts: ImportCounts;
  created_at: string;
  updated_at: string;
};

export type ImportList = { items: ImportSummary[]; page: Page };

export type ImportRow = {
  line_no: number;
  posted_at: string;
  payee: string;
  description: string;
  amount: string;
  balance_after: string | null;
  suggested_category_id: string | null;
  category_id: string | null;
  status: 'pending' | 'accepted' | 'skipped';
  duplicate_of_transaction_id: string | null;
  duplicate_posted_at: string | null;
  duplicate_amount: string | null;
  transaction_id: string | null;
};

export type ImportRowList = { items: ImportRow[]; page: Page };

export type ImportCommitResult = { imported: number; skipped: number; duplicates: number };

export type UploadResult = { id: string; status: ImportStatus };
