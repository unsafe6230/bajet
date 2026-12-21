import { useMutation, useQuery, useQueryClient } from "@tanstack/vue-query";
import { computed, toValue, type MaybeRefOrGetter } from "vue";

import { undoTreeSchema, type UndoTree } from "@/lib/contracts/undo";
import { requestJson } from "@/lib/http";

import { keys } from "./keys";

export function useUndoTreeQuery(budgetId: MaybeRefOrGetter<string>) {
  return useQuery({
    queryKey: computed(() => keys.undo(toValue(budgetId))),
    queryFn: () => requestJson(`/api/v1/budgets/${toValue(budgetId)}/undo`, undoTreeSchema),
    enabled: () => toValue(budgetId).length > 0,
    refetchInterval: 3000,
    refetchOnWindowFocus: true,
    staleTime: 0,
  });
}

async function invalidateAfterHistory(client: ReturnType<typeof useQueryClient>, budgetId: string): Promise<void> {
  await Promise.all([
    client.invalidateQueries({ queryKey: keys.undo(budgetId) }),
    client.invalidateQueries({ queryKey: ["budget", budgetId] }),
    client.invalidateQueries({ queryKey: ["transactions", budgetId] }),
    client.invalidateQueries({ queryKey: ["accounts", budgetId] }),
    client.invalidateQueries({ queryKey: ["categories", budgetId] }),
    client.invalidateQueries({ queryKey: ["payees", budgetId] }),
    client.invalidateQueries({ queryKey: ["targets", budgetId] }),
    client.invalidateQueries({ queryKey: ["budget-months", budgetId] }),
    client.invalidateQueries({ queryKey: ["reflect-trend", budgetId] }),
    client.invalidateQueries({ queryKey: ["imports", budgetId] }),
    client.invalidateQueries({ queryKey: ["attachments", budgetId] }),
    client.invalidateQueries({ queryKey: ["audit"] }),
  ]);
}

export interface UndoStepVariables {
  budgetId: string;
  action: "undo" | "redo";
}

export function useUndoStepMutation() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (variables: UndoStepVariables) =>
      requestJson<UndoTree>(
        `/api/v1/budgets/${variables.budgetId}/undo${variables.action === "redo" ? "/redo" : ""}`,
        undoTreeSchema,
        { method: "POST" },
      ),
    onSuccess: async (data, variables) => {
      client.setQueryData(keys.undo(variables.budgetId), data);
      await invalidateAfterHistory(client, variables.budgetId);
    },
  });
}

export interface UndoCheckoutVariables {
  budgetId: string;
  nodeId: string | null;
}

export function useUndoCheckoutMutation() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (variables: UndoCheckoutVariables) =>
      requestJson<UndoTree>(`/api/v1/budgets/${variables.budgetId}/undo/checkout`, undoTreeSchema, {
        method: "POST",
        body: { node_id: variables.nodeId },
      }),
    onSuccess: async (data, variables) => {
      client.setQueryData(keys.undo(variables.budgetId), data);
      await invalidateAfterHistory(client, variables.budgetId);
    },
  });
}
