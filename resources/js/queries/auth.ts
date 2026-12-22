import { useMutation, useQuery, useQueryClient } from "@tanstack/vue-query";
import { useRouter } from "vue-router";
import { z } from "zod";

import { clearActiveBudget } from "@/lib/activeBudget";
import { loginResponseSchema, setupResultSchema, setupStatusSchema, type SetupResult } from "@/lib/contracts/auth";
import { meSchema } from "@/lib/contracts/me";
import { requestJson } from "@/lib/http";
import { resetSession } from "@/lib/session";

export function useMeQuery() {
  return useQuery({ queryKey: ["me"], queryFn: () => requestJson("/api/v1/me", meSchema), retry: false });
}

export function useSetupStatusQuery() {
  return useQuery({
    queryKey: ["setup", "status"],
    queryFn: () => requestJson("/api/v1/setup", setupStatusSchema),
    retry: false,
  });
}

export interface LoginInput {
  username: string;
  password: string;
}

export function useLoginMutation() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: LoginInput) =>
      requestJson("/api/v1/auth/login", loginResponseSchema, { method: "POST", body: input }),
    onSuccess: async () => {
      resetSession();
      await client.invalidateQueries({ queryKey: ["me"] });
    },
  });
}

export interface RegisterInput {
  username: string;
  display_name: string;
  password: string;
}

export function useRegisterMutation() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: RegisterInput) =>
      requestJson("/api/v1/auth/register", loginResponseSchema, { method: "POST", body: input }),
    onSuccess: async () => {
      resetSession();
      await client.invalidateQueries({ queryKey: ["me"] });
    },
  });
}

export function useLogoutMutation() {
  const client = useQueryClient();
  const router = useRouter();
  return useMutation({
    mutationFn: () => requestJson("/api/v1/auth/logout", z.unknown(), { method: "POST" }),
    onSuccess: async () => {
      resetSession();
      clearActiveBudget();
      client.clear();
      await router.push("/login");
    },
  });
}

export interface SetupInput {
  username: string;
  display_name: string;
  password: string;
  budget_name: string;
}

export function useSetupMutation() {
  const client = useQueryClient();
  return useMutation<SetupResult, Error, SetupInput>({
    mutationFn: (input) => requestJson("/api/v1/setup", setupResultSchema, { method: "POST", body: input }),
    onSuccess: async () => {
      resetSession();
      await client.invalidateQueries({ queryKey: ["me"] });
      await client.invalidateQueries({ queryKey: ["setup", "status"] });
    },
  });
}
