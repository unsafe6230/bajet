import { useMutation, useQuery, useQueryClient } from "@tanstack/vue-query";

import { adminSiteSettingsSchema, publicAuthProvidersSchema, type SiteSettingsUpdate } from "@/lib/contracts/site";
import { requestJson } from "@/lib/http";

export function usePublicAuthProvidersQuery() {
  return useQuery({
    queryKey: ["auth", "providers"],
    queryFn: () => requestJson("/api/v1/auth/providers", publicAuthProvidersSchema),
    retry: false,
  });
}

export function useAdminSiteSettingsQuery() {
  return useQuery({
    queryKey: ["admin", "site"],
    queryFn: () => requestJson("/api/v1/admin/site", adminSiteSettingsSchema),
  });
}

export function useUpdateSiteSettingsMutation() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: SiteSettingsUpdate) =>
      requestJson("/api/v1/admin/site", adminSiteSettingsSchema, { method: "PUT", body: input }),
    onSuccess: (data) => {
      client.setQueryData(["admin", "site"], data);
      void client.invalidateQueries({ queryKey: ["auth", "providers"] });
    },
  });
}
