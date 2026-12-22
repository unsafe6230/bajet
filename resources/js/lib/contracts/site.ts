import { z } from "zod";

export const providerIdSchema = z.enum(["oidc", "google", "apple"]);

export const providerSettingsSchema = z.object({
  enabled: z.boolean(),
  client_id: z.string(),
  issuer_url: z.string().optional(),
  scopes: z.string(),
  team_id: z.string().optional(),
  key_id: z.string().optional(),
  has_client_secret: z.boolean(),
  has_private_key: z.boolean(),
  redirect_url: z.string(),
});

export const adminSiteSettingsSchema = z.object({
  public_registration: z.boolean(),
  providers: z.object({ oidc: providerSettingsSchema, google: providerSettingsSchema, apple: providerSettingsSchema }),
});

export const publicAuthProvidersSchema = z.object({
  public_registration: z.boolean(),
  providers: z.array(z.object({ id: providerIdSchema })),
});

export type ProviderID = z.infer<typeof providerIdSchema>;
export type AdminSiteSettings = z.infer<typeof adminSiteSettingsSchema>;
export type PublicAuthProviders = z.infer<typeof publicAuthProvidersSchema>;

export interface ProviderUpdate {
  enabled?: boolean;
  client_id?: string;
  client_secret?: string;
  issuer_url?: string;
  scopes?: string;
  team_id?: string;
  key_id?: string;
  private_key?: string;
}

export interface SiteSettingsUpdate {
  public_registration?: boolean;
  providers?: Partial<Record<ProviderID, ProviderUpdate>>;
}
