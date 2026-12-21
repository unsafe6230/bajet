import { z } from "zod";

export const undoNodeSchema = z.object({
  id: z.string(),
  parent_id: z.string().nullable(),
  action: z.string(),
  label_key: z.string(),
  label_params: z.record(z.string(), z.unknown()),
  target: z.string(),
  created_at: z.string(),
  depth: z.number().int(),
  active: z.boolean(),
  on_head_path: z.boolean(),
});

export const undoTreeSchema = z.object({
  head_id: z.string().nullable(),
  redo_id: z.string().nullable(),
  nodes: z.array(undoNodeSchema),
});

export type UndoNode = z.infer<typeof undoNodeSchema>;
export type UndoTree = z.infer<typeof undoTreeSchema>;
