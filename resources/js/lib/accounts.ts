import type { MessageKey } from "@/i18n/id";

export interface AccountKindDefinition {
  value: string;
  labelKey: MessageKey;
  group: "budget" | "debt" | "tracking" | "legacy";
  liability: boolean;
}

export const ACCOUNT_KINDS: readonly AccountKindDefinition[] = [
  { value: "checking", labelKey: "account.kindChecking", group: "budget", liability: false },
  { value: "savings", labelKey: "account.kindSavings", group: "budget", liability: false },
  { value: "cash", labelKey: "account.kindCash", group: "budget", liability: false },
  { value: "e_wallet", labelKey: "account.kindEWallet", group: "budget", liability: false },
  { value: "credit_card", labelKey: "account.kindCreditCard", group: "budget", liability: true },
  { value: "line_of_credit", labelKey: "account.kindLineOfCredit", group: "budget", liability: true },
  { value: "mortgage", labelKey: "account.kindMortgage", group: "debt", liability: true },
  { value: "auto_loan", labelKey: "account.kindAutoLoan", group: "debt", liability: true },
  { value: "student_loan", labelKey: "account.kindStudentLoan", group: "debt", liability: true },
  { value: "personal_loan", labelKey: "account.kindPersonalLoan", group: "debt", liability: true },
  { value: "medical_debt", labelKey: "account.kindMedicalDebt", group: "debt", liability: true },
  { value: "other_debt", labelKey: "account.kindOtherDebt", group: "debt", liability: true },
  { value: "asset", labelKey: "account.kindAsset", group: "tracking", liability: false },
  { value: "liability", labelKey: "account.kindLiability", group: "tracking", liability: true },
  { value: "loan", labelKey: "account.kindLoan", group: "legacy", liability: true },
  { value: "tracking", labelKey: "account.kindTracking", group: "legacy", liability: false },
];

export const ACCOUNT_TYPE_GROUPS: readonly {
  id: "budget" | "debt" | "tracking";
  labelKey: MessageKey;
  hintKey: MessageKey;
}[] = [
  { id: "budget", labelKey: "account.groupBudget", hintKey: "account.groupBudgetHint" },
  { id: "debt", labelKey: "account.groupDebt", hintKey: "account.groupDebtHint" },
  { id: "tracking", labelKey: "account.groupTracking", hintKey: "account.groupTrackingHint" },
];

export function accountKindLabelKey(value: string): MessageKey | null {
  return ACCOUNT_KINDS.find((kind) => kind.value === value)?.labelKey ?? null;
}

export function isLiabilityAccountKind(value: string): boolean {
  return ACCOUNT_KINDS.some((kind) => kind.value === value && kind.liability);
}

export function isOnBudgetAccountKind(value: string): boolean {
  return ACCOUNT_KINDS.some((kind) => kind.value === value && kind.group === "budget");
}

export function kindsInGroup(group: string): AccountKindDefinition[] {
  return ACCOUNT_KINDS.filter((kind) => kind.group === group);
}
