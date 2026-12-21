import type { MessageKey, MessageParams } from "@/i18n/id";
import { t } from "@/i18n/id";
import type { UndoNode } from "@/lib/contracts/undo";

export function undoLabel(node: Pick<UndoNode, "label_key" | "label_params">): string {
  return t(node.label_key as MessageKey, node.label_params as MessageParams);
}

export function undoShortLabel(node: Pick<UndoNode, "label_key">): string {
  return t(node.label_key as MessageKey);
}
