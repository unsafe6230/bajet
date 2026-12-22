import { useToast } from "@nuxt/ui/composables/useToast";
import { computed, ref, toValue, watch, type MaybeRefOrGetter } from "vue";

import { t } from "@/i18n/id";
import { undoShortLabel } from "@/lib/undo";
import { useUndoCheckoutMutation, useUndoStepMutation, useUndoTreeQuery } from "@/queries/undo";

const undoOpen = ref(false);

export function useUndo(budgetId: MaybeRefOrGetter<string>) {
  const toast = useToast();
  const tree = useUndoTreeQuery(budgetId);
  const step = useUndoStepMutation();
  const checkout = useUndoCheckoutMutation();
  const busy = computed(() => step.isPending.value || checkout.isPending.value);
  const data = computed(() => tree.data.value);
  const activeNode = computed(() => data.value?.nodes.find((node) => node.active) ?? null);
  const canUndo = computed(() => activeNode.value !== null);
  const canRedo = computed(() => Boolean(data.value?.redo_id));

  function openHistory(): void {
    undoOpen.value = true;
  }

  function showError(cause: unknown): void {
    const title = cause instanceof Error ? cause.message : t("undo.conflict");
    toast.add({ title, color: "error", duration: 5000 });
  }

  async function performUndo(): Promise<void> {
    const node = activeNode.value;
    if (!node || busy.value) {
      return;
    }
    try {
      await step.mutateAsync({ budgetId: toValue(budgetId), action: "undo" });
      toast.add({
        title: t("undo.doneUndo", { label: undoShortLabel(node) }),
        actions: [{ label: t("undo.redo"), onClick: () => void performRedo() }],
      });
    } catch (cause) {
      showError(cause);
    }
  }

  async function performRedo(): Promise<void> {
    if (!canRedo.value || busy.value) {
      return;
    }
    const target = data.value?.nodes.find((node) => node.id === data.value?.redo_id) ?? null;
    try {
      await step.mutateAsync({ budgetId: toValue(budgetId), action: "redo" });
      toast.add({
        title: t("undo.doneRedo", { label: target ? undoShortLabel(target) : "" }),
        actions: [{ label: t("undo.undo"), onClick: () => void performUndo() }],
      });
    } catch (cause) {
      showError(cause);
    }
  }

  async function checkoutUndo(nodeId: string | null): Promise<void> {
    if (busy.value) {
      return;
    }
    const node = nodeId ? (data.value?.nodes.find((item) => item.id === nodeId) ?? null) : null;
    try {
      await checkout.mutateAsync({ budgetId: toValue(budgetId), nodeId });
      toast.add({ title: t("undo.doneCheckout", { label: node ? undoShortLabel(node) : t("undo.root") }) });
    } catch (cause) {
      showError(cause);
    }
  }

  watch(undoOpen, (open) => {
    if (open) {
      void tree.refetch();
    }
  });

  return {
    undoOpen,
    tree,
    busy,
    data,
    activeNode,
    canUndo,
    canRedo,
    openHistory,
    performUndo,
    performRedo,
    checkoutUndo,
  };
}
