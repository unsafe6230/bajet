import { useToast } from "@nuxt/ui/composables/useToast";
import { useMutation, useQuery, useQueryClient } from "@tanstack/vue-query";
import { computed, toValue, type MaybeRefOrGetter } from "vue";

import { t } from "@/i18n/id";
import {
  attachmentListSchema,
  importCommitResultSchema,
  importListSchema,
  importRowListSchema,
  importSchema,
  importUploadSchema,
  type ImportStatus,
} from "@/lib/contracts/imports";
import { RequestError, requestJson, requestMultipart } from "@/lib/http";

import { invalidateTransactions, keys } from "./keys";

export interface ImportRowFilters {
  status?: string;
  duplicate?: boolean;
  page?: number;
}

export function importStatusLabel(status: ImportStatus): string {
  switch (status) {
    case "parsing":
      return t("import.statusParsing");
    case "needs_review":
      return t("import.statusReview");
    case "committed":
      return t("import.statusCommitted");
    default:
      return t("import.statusFailed");
  }
}

export function importStatusColor(status: ImportStatus): "warning" | "info" | "success" | "error" {
  switch (status) {
    case "parsing":
      return "warning";
    case "needs_review":
      return "info";
    case "committed":
      return "success";
    default:
      return "error";
  }
}

function errorMessage(cause: unknown): string {
  if (cause instanceof RequestError) {
    if (cause.status === 413) {
      return t("import.errorTooLarge");
    }
    if (cause.problem?.code === "password_required") {
      return t("import.errorPasswordRequired");
    }
    if (cause.problem?.code === "password_incorrect") {
      return t("import.errorPasswordIncorrect");
    }
    return cause.problem?.message ?? cause.message;
  }
  return String(cause);
}

function rowsPath(budgetId: string, id: string, filters: ImportRowFilters): string {
  const params = new URLSearchParams();
  params.set("page", String(filters.page ?? 1));
  params.set("per_page", "100");
  if (filters.status) {
    params.set("status", filters.status);
  }
  if (filters.duplicate !== undefined) {
    params.set("duplicate", String(filters.duplicate));
  }
  return `/api/v1/imports/${id}/rows?${params.toString()}`;
}

export function useImportsQuery(budgetId: MaybeRefOrGetter<string>, page: MaybeRefOrGetter<number>) {
  return useQuery({
    queryKey: computed(() => keys.imports(toValue(budgetId), toValue(page))),
    queryFn: () => requestJson(`/api/v1/imports?page=${toValue(page)}&per_page=50`, importListSchema),
    enabled: () => toValue(budgetId).length > 0,
    refetchInterval: (query) => (query.state.data?.items.some((item) => item.status === "parsing") ? 2000 : false),
  });
}

export function useImportQuery(budgetId: MaybeRefOrGetter<string>, id: MaybeRefOrGetter<string>) {
  return useQuery({
    queryKey: computed(() => keys.import(toValue(budgetId), toValue(id))),
    queryFn: () => requestJson(`/api/v1/imports/${toValue(id)}`, importSchema),
    enabled: () => toValue(budgetId).length > 0 && toValue(id).length > 0,
    refetchInterval: (query) => (query.state.data?.status === "parsing" ? 2000 : false),
  });
}

export function useImportRowsQuery(
  budgetId: MaybeRefOrGetter<string>,
  id: MaybeRefOrGetter<string>,
  filters: MaybeRefOrGetter<ImportRowFilters>,
) {
  return useQuery({
    queryKey: computed(() => keys.importRows(toValue(budgetId), toValue(id), toValue(filters))),
    queryFn: () => requestJson(rowsPath(toValue(budgetId), toValue(id), toValue(filters)), importRowListSchema),
    enabled: () => toValue(budgetId).length > 0 && toValue(id).length > 0,
  });
}

export function useUploadImportMutation(budgetId: MaybeRefOrGetter<string>) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (variables: { file: File; accountId: string; password: string }) => {
      const form = new FormData();
      form.set("file", variables.file);
      form.set("account_id", variables.accountId);
      if (variables.password !== "") {
        form.set("password", variables.password);
      }
      return requestMultipart("/api/v1/imports", importUploadSchema, form);
    },
    onSuccess: () => client.invalidateQueries({ queryKey: ["imports", toValue(budgetId)] }),
  });
}

export function useUpdateImportRowsMutation(budgetId: MaybeRefOrGetter<string>) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (variables: { id: string; rows: { line_no: number; status: string; category_id?: string | null }[] }) =>
      requestJson(`/api/v1/imports/${variables.id}/rows`, importSchema, {
        method: "PATCH",
        body: { rows: variables.rows },
      }),
    onSuccess: (_data, variables) => {
      void client.invalidateQueries({ queryKey: keys.import(toValue(budgetId), variables.id) });
      void client.invalidateQueries({ queryKey: ["import-rows", toValue(budgetId), variables.id] });
    },
  });
}

export function useCommitImportMutation(budgetId: MaybeRefOrGetter<string>) {
  const client = useQueryClient();
  const toast = useToast();
  return useMutation({
    mutationFn: (variables: { id: string; commitPending: boolean }) =>
      requestJson(`/api/v1/imports/${variables.id}/commit`, importCommitResultSchema, {
        method: "POST",
        body: { commit_pending: variables.commitPending },
      }),
    onError: (cause) => toast.add({ title: errorMessage(cause), color: "error", duration: 5000 }),
    onSuccess: (result, variables) => {
      toast.add({ title: t("import.committed", { count: result.imported }), duration: 4000 });
      void client.invalidateQueries({ queryKey: keys.import(toValue(budgetId), variables.id) });
      void client.invalidateQueries({ queryKey: ["imports", toValue(budgetId)] });
      void client.invalidateQueries({ queryKey: ["import-rows", toValue(budgetId), variables.id] });
      void invalidateTransactions(client, toValue(budgetId), new Date().toISOString().slice(0, 7));
    },
  });
}

export function useRetryImportMutation(budgetId: MaybeRefOrGetter<string>) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (variables: { id: string; bank: string; password: string }) =>
      requestJson(`/api/v1/imports/${variables.id}/retry`, importUploadSchema, {
        method: "POST",
        body: { bank: variables.bank, password: variables.password },
      }),
    onSuccess: (_data, variables) => {
      void client.invalidateQueries({ queryKey: keys.import(toValue(budgetId), variables.id) });
      void client.invalidateQueries({ queryKey: ["imports", toValue(budgetId)] });
    },
  });
}

export function useDeleteImportMutation(budgetId: MaybeRefOrGetter<string>) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => requestJson(`/api/v1/imports/${id}`, importSchema, { method: "DELETE" }),
    onSuccess: () => client.invalidateQueries({ queryKey: ["imports", toValue(budgetId)] }),
  });
}

export function useAttachmentsQuery(budgetId: MaybeRefOrGetter<string>, page: MaybeRefOrGetter<number>) {
  return useQuery({
    queryKey: computed(() => keys.attachments(toValue(budgetId), toValue(page))),
    queryFn: () => requestJson(`/api/v1/attachments?page=${toValue(page)}&per_page=50`, attachmentListSchema),
    enabled: () => toValue(budgetId).length > 0,
  });
}

export function useDeleteAttachmentsMutation(budgetId: MaybeRefOrGetter<string>) {
  const client = useQueryClient();
  const toast = useToast();
  return useMutation({
    mutationFn: (variables: { ids: string[]; all: boolean }) => {
      const path = variables.all ? "/api/v1/attachments" : `/api/v1/attachments?ids=${variables.ids.join(",")}`;
      return requestJson(path, attachmentListSchema, {
        method: "DELETE",
        body: variables.all ? { all: true } : undefined,
      });
    },
    onError: (cause) => toast.add({ title: errorMessage(cause), color: "error", duration: 5000 }),
    onSuccess: () => client.invalidateQueries({ queryKey: ["attachments", toValue(budgetId)] }),
  });
}

export { errorMessage as importErrorMessage };
