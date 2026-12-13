import { useMutation, useQuery, useQueryClient } from "@tanstack/vue-query";
import { z } from "zod";

import { backupFileSchema, backupPruneSchema, backupStatusSchema } from "@/lib/contracts/backup";
import { requestJson } from "@/lib/http";

import { keys } from "./keys";

export function useBackupStatusQuery() {
  return useQuery({
    queryKey: keys.backup,
    queryFn: () => requestJson("/api/v1/backup", backupStatusSchema),
    refetchInterval: (query) => (query.state.data?.running ? 1000 : false),
  });
}

export function useCreateBackupMutation() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: () => requestJson("/api/v1/backup", backupFileSchema, { method: "POST" }),
    onSuccess: () => client.invalidateQueries({ queryKey: keys.backup }),
  });
}

export function usePruneBackupsMutation() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (keep: number) =>
      requestJson("/api/v1/backup/prune", backupPruneSchema, { method: "POST", body: { keep } }),
    onSuccess: () => client.invalidateQueries({ queryKey: keys.backup }),
  });
}

export function useDeleteBackupMutation() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (filename: string) =>
      requestJson(`/api/v1/backup/${encodeURIComponent(filename)}`, z.unknown(), { method: "DELETE" }),
    onSuccess: () => client.invalidateQueries({ queryKey: keys.backup }),
  });
}
