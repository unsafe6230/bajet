import { useMutation, useQuery, useQueryClient } from "@tanstack/vue-query";
import { z } from "zod";

import { adminUserListSchema, adminUserSchema, type AdminUser } from "@/lib/contracts/admin";
import { requestJson } from "@/lib/http";

const usersKey = ["admin", "users"] as const;

export function useAdminUsersQuery() {
  return useQuery({ queryKey: usersKey, queryFn: () => requestJson("/api/v1/users", adminUserListSchema) });
}

export interface CreateAdminUserBody {
  username: string;
  display_name: string;
  password: string;
  locale: string;
  is_admin: boolean;
}

export function useCreateAdminUserMutation() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (body: CreateAdminUserBody) =>
      requestJson<AdminUser>("/api/v1/users", adminUserSchema, { method: "POST", body }),
    onSuccess: () => client.invalidateQueries({ queryKey: usersKey }),
  });
}

export interface UpdateAdminUserVariables {
  publicId: string;
  displayName: string;
  locale: string;
}

export function useUpdateAdminUserMutation() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (variables: UpdateAdminUserVariables) =>
      requestJson<AdminUser>(`/api/v1/users/${variables.publicId}`, adminUserSchema, {
        method: "PATCH",
        body: { display_name: variables.displayName, locale: variables.locale },
      }),
    onSuccess: () => client.invalidateQueries({ queryKey: usersKey }),
  });
}

export interface SetAdminPasswordVariables {
  publicId: string;
  password: string;
}

export function useSetAdminPasswordMutation() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (variables: SetAdminPasswordVariables) =>
      requestJson(`/api/v1/users/${variables.publicId}/password`, z.unknown(), {
        method: "POST",
        body: { password: variables.password },
      }),
    onSuccess: () => client.invalidateQueries({ queryKey: usersKey }),
  });
}

export interface SetAdminActiveVariables {
  publicId: string;
  active: boolean;
}

export function useSetAdminActiveMutation() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (variables: SetAdminActiveVariables) =>
      requestJson(`/api/v1/users/${variables.publicId}/active`, z.unknown(), {
        method: "POST",
        body: { is_active: variables.active },
      }),
    onSuccess: () => client.invalidateQueries({ queryKey: usersKey }),
  });
}

export interface SetAdminRoleVariables {
  publicId: string;
  admin: boolean;
}

export function useSetAdminRoleMutation() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (variables: SetAdminRoleVariables) =>
      requestJson(`/api/v1/users/${variables.publicId}/admin`, z.unknown(), {
        method: "POST",
        body: { is_admin: variables.admin },
      }),
    onSuccess: () => client.invalidateQueries({ queryKey: usersKey }),
  });
}
