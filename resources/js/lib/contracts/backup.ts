import { z } from "zod";

export const backupFileSchema = z.object({ filename: z.string(), size_bytes: z.number(), created_at: z.string() });

export const backupStatusSchema = z.object({
  database_bytes: z.number(),
  attachment_count: z.number(),
  attachment_bytes: z.number(),
  schema_version: z.number(),
  running: z.boolean(),
  last_backup_at: z.string(),
  backups: z.array(backupFileSchema),
});

export const backupPruneSchema = z.object({ removed: z.array(backupFileSchema), keep: z.number() });

export type BackupFile = z.infer<typeof backupFileSchema>;
export type BackupStatus = z.infer<typeof backupStatusSchema>;
