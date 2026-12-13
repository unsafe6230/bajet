import { Directory, File, Paths } from 'expo-file-system';
import type { ApiClient } from './client';
import type {
  ImportCommitResult,
  ImportList,
  ImportRow,
  ImportRowList,
  ImportSummary,
  UploadResult,
} from './types';

export function listImports(client: ApiClient): Promise<ImportList> {
  return client.get<ImportList>('/api/v1/imports?per_page=50');
}

export function getImport(client: ApiClient, id: string): Promise<ImportSummary> {
  return client.get<ImportSummary>(`/api/v1/imports/${id}`);
}

export function listImportRows(client: ApiClient, id: string): Promise<ImportRowList> {
  return client.get<ImportRowList>(`/api/v1/imports/${id}/rows?per_page=200`);
}

export type PickedFile = { uri: string; name: string; size?: number; mimeType?: string };

const uploadDir = new Directory(Paths.document, 'imports');

/**
 * The document picker copies into the cache directory, which Android may purge
 * between picking and pressing upload. Move the file into app documents first.
 */
export function stageUpload(file: PickedFile): PickedFile {
  uploadDir.create({ intermediates: true, idempotent: true });
  const safeName = file.name.replace(/[^\w.-]+/g, '_');
  const target = new File(uploadDir, `${Date.now()}-${safeName}`);
  new File(file.uri).copy(target);
  return { ...file, uri: target.uri };
}

export function discardStaged(file: PickedFile | null): void {
  if (!file) return;
  try {
    const staged = new File(file.uri);
    if (staged.exists) {
      staged.delete();
    }
  } catch {
    return;
  }
}

export function uploadImport(
  client: ApiClient,
  accountId: string,
  file: PickedFile,
  password: string,
): Promise<UploadResult> {
  const form = new FormData();
  form.append('account_id', accountId);
  if (password.trim()) {
    form.append('password', password);
  }
  const picked = new File(file.uri);
  form.append('file', picked as unknown as Blob, file.name);
  return client.upload<UploadResult>('/api/v1/imports', form);
}

export type RowChange = {
  line_no: number;
  status: 'pending' | 'accepted' | 'skipped';
  category_id?: string | null;
};

export function updateRows(client: ApiClient, id: string, rows: RowChange[]): Promise<ImportSummary> {
  return client.patch<ImportSummary>(`/api/v1/imports/${id}/rows`, { rows });
}

export function commitImport(
  client: ApiClient,
  id: string,
  commitPending: boolean,
): Promise<ImportCommitResult> {
  return client.post<ImportCommitResult>(`/api/v1/imports/${id}/commit`, {
    commit_pending: commitPending,
  });
}

export function retryImport(client: ApiClient, id: string, password: string): Promise<UploadResult> {
  return client.post<UploadResult>(`/api/v1/imports/${id}/retry`, { password });
}

export function isParsing(item: ImportSummary | undefined): boolean {
  return item?.status === 'parsing';
}

export function importStatusLabel(status: ImportSummary['status']): string {
  switch (status) {
    case 'parsing':
      return 'Sedang dibaca';
    case 'needs_review':
      return 'Perlu dicek';
    case 'committed':
      return 'Selesai';
    case 'failed':
      return 'Gagal';
  }
}
