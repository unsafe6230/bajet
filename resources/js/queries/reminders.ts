import { useToast } from "@nuxt/ui/composables/useToast";
import { useMutation, useQuery, useQueryClient } from "@tanstack/vue-query";
import { computed, toValue, type MaybeRefOrGetter } from "vue";

import {
  calendarSchema,
  reminderListSchema,
  reminderSchema,
  type Reminder,
  type ReminderRecurrence,
} from "@/lib/contracts/reminders";
import { RequestError, requestJson } from "@/lib/http";

import { keys } from "./keys";

function errorMessage(cause: unknown): string {
  return cause instanceof RequestError ? (cause.problem?.message ?? cause.message) : String(cause);
}

export function useRemindersQuery(budgetId: MaybeRefOrGetter<string>) {
  return useQuery({
    queryKey: computed(() => keys.reminders(toValue(budgetId))),
    queryFn: () => requestJson(`/api/v1/budgets/${toValue(budgetId)}/reminders`, reminderListSchema),
    enabled: () => toValue(budgetId).length > 0,
  });
}

export function useCalendarQuery(
  budgetId: MaybeRefOrGetter<string>,
  from: MaybeRefOrGetter<string>,
  to: MaybeRefOrGetter<string>,
) {
  return useQuery({
    queryKey: computed(() => keys.calendar(toValue(budgetId), toValue(from), toValue(to))),
    queryFn: () =>
      requestJson(
        `/api/v1/budgets/${toValue(budgetId)}/calendar?from=${toValue(from)}&to=${toValue(to)}`,
        calendarSchema,
      ),
    enabled: () => toValue(budgetId).length > 0 && toValue(from).length > 0 && toValue(to).length > 0,
  });
}

export interface ReminderBody {
  title: string;
  notes?: string;
  due_on: string;
  recurrence?: ReminderRecurrence;
  repeat_every?: number;
  lead_days?: number;
  amount?: string;
  category_public_id?: string;
  is_active?: boolean;
}

export interface ReminderMutationVariables {
  budgetId: string;
  body: ReminderBody;
}

export interface ReminderUpdateVariables {
  budgetId: string;
  reminderId: string;
  body: Partial<ReminderBody>;
}

function invalidateReminder(client: ReturnType<typeof useQueryClient>, budgetId: string): Promise<void> {
  return Promise.all([
    client.invalidateQueries({ queryKey: keys.reminders(budgetId) }),
    client.invalidateQueries({ queryKey: ["calendar", budgetId] }),
  ]).then(() => undefined);
}

export function useCreateReminderMutation() {
  const client = useQueryClient();
  const toast = useToast();
  return useMutation({
    mutationFn: (variables: ReminderMutationVariables) =>
      requestJson<Reminder>(`/api/v1/budgets/${variables.budgetId}/reminders`, reminderSchema, {
        method: "POST",
        body: variables.body,
      }),
    onError: (cause) => toast.add({ title: errorMessage(cause), color: "error", duration: 5000 }),
    onSuccess: (_data, variables) => invalidateReminder(client, variables.budgetId),
  });
}

export function useUpdateReminderMutation() {
  const client = useQueryClient();
  const toast = useToast();
  return useMutation({
    mutationFn: (variables: ReminderUpdateVariables) =>
      requestJson<Reminder>(`/api/v1/budgets/${variables.budgetId}/reminders/${variables.reminderId}`, reminderSchema, {
        method: "PATCH",
        body: variables.body,
      }),
    onError: (cause) => toast.add({ title: errorMessage(cause), color: "error", duration: 5000 }),
    onSuccess: (_data, variables) => invalidateReminder(client, variables.budgetId),
  });
}

export function useDeleteReminderMutation() {
  const client = useQueryClient();
  const toast = useToast();
  return useMutation({
    mutationFn: (variables: { budgetId: string; reminderId: string }) =>
      requestJson(`/api/v1/budgets/${variables.budgetId}/reminders/${variables.reminderId}`, reminderSchema, {
        method: "DELETE",
      }),
    onError: (cause) => toast.add({ title: errorMessage(cause), color: "error", duration: 5000 }),
    onSuccess: (_data, variables) => invalidateReminder(client, variables.budgetId),
  });
}

export function useCompleteReminderMutation() {
  const client = useQueryClient();
  const toast = useToast();
  return useMutation({
    mutationFn: (variables: { budgetId: string; reminderId: string }) =>
      requestJson<Reminder>(
        `/api/v1/budgets/${variables.budgetId}/reminders/${variables.reminderId}/complete`,
        reminderSchema,
        { method: "POST" },
      ),
    onError: (cause) => toast.add({ title: errorMessage(cause), color: "error", duration: 5000 }),
    onSuccess: (_data, variables) => invalidateReminder(client, variables.budgetId),
  });
}
