import { useMemo, useState } from 'react';
import {
  FlatList,
  Pressable,
  RefreshControl,
  StyleSheet,
  View,
} from 'react-native';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import * as DocumentPicker from 'expo-document-picker';
import { useRouter } from 'expo-router';
import { describeApiError } from '../../src/api/client';
import {
  discardStaged,
  listImports,
  stageUpload,
  uploadImport,
  type PickedFile,
} from '../../src/api/imports';
import { listAccounts } from '../../src/api/transactions';
import type { ImportSummary } from '../../src/api/types';
import { useApi } from '../../src/lib/api';
import { useAuth } from '../../src/lib/auth';
import { dateLabel } from '../../src/lib/dates';
import { useParsingPoll } from '../../src/lib/polling';
import { queryKeys } from '../../src/lib/query';
import { id, statusText } from '../../src/i18n/id';
import { ActionButton, AppText, ErrorBanner, Field, Loading, Screen } from '../../src/ui/primitives';
import { Badge, EmptyState } from '../../src/ui/lists';
import { ModalSheet } from '../../src/ui/ModalSheet';
import { colors, radius, spacing } from '../../src/ui/theme';

const maxFileSize = 16 * 1024 * 1024;

function statusTone(status: ImportSummary['status']): 'muted' | 'warning' | 'success' | 'danger' {
  if (status === 'parsing') return 'warning';
  if (status === 'needs_review') return 'muted';
  if (status === 'committed') return 'success';
  return 'danger';
}

export default function ImportScreen() {
  const router = useRouter();
  const queryClient = useQueryClient();
  const { session } = useAuth();
  const api = useApi();
  const budgetId = session?.budget.public_id ?? '';
  const [file, setFile] = useState<PickedFile | null>(null);
  const [accountId, setAccountId] = useState<string | null>(null);
  const [password, setPassword] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [picker, setPicker] = useState(false);

  const imports = useQuery({
    queryKey: queryKeys.imports(budgetId),
    queryFn: () => listImports(api!),
    enabled: Boolean(api && budgetId),
  });
  const accounts = useQuery({
    queryKey: queryKeys.accounts(budgetId),
    queryFn: () => listAccounts(api!, budgetId),
    enabled: Boolean(api && budgetId),
  });

  const hasParsing = useMemo(
    () => imports.data?.items.some((item) => item.status === 'parsing') ?? false,
    [imports.data],
  );
  useParsingPoll(() => void imports.refetch(), hasParsing);

  const upload = useMutation({
    mutationFn: () => uploadImport(api!, accountId!, file!, password),
    onSuccess: (result) => {
      discardStaged(file);
      setFile(null);
      setPassword('');
      setPicker(false);
      void queryClient.invalidateQueries({ queryKey: queryKeys.imports(budgetId) });
      router.push({ pathname: '/import/[id]', params: { id: result.id } });
    },
    onError: (cause) => setError(describeApiError(cause)),
  });

  const chooseFile = async () => {
    setError(null);
    const result = await DocumentPicker.getDocumentAsync({
      type: 'application/pdf',
      copyToCacheDirectory: true,
      multiple: false,
    });
    if (result.canceled) return;
    const asset = result.assets[0];
    if (!asset) return;
    if (asset.size && asset.size > maxFileSize) {
      setError(id.import.tooLarge);
      return;
    }
    try {
      setFile(
        stageUpload({
          uri: asset.uri,
          name: asset.name,
          size: asset.size ?? undefined,
          mimeType: asset.mimeType ?? 'application/pdf',
        }),
      );
    } catch (cause) {
      setError(describeApiError(cause));
      return;
    }
    setAccountId(accounts.data?.[0]?.public_id ?? null);
    setPicker(true);
  };

  return (
    <Screen>
      <View style={styles.header}>
        <AppText size="hero" weight="700">{id.import.title}</AppText>
        <ActionButton title={id.import.upload} onPress={() => void chooseFile()} />
        {imports.error ? <ErrorBanner message={describeApiError(imports.error)} /> : null}
      </View>
      {imports.isPending ? <Loading /> : null}
      <FlatList
        data={imports.data?.items ?? []}
        keyExtractor={(item) => item.public_id}
        contentContainerStyle={styles.list}
        refreshControl={
          <RefreshControl
            refreshing={imports.isRefetching}
            onRefresh={() => void imports.refetch()}
            tintColor={colors.brand}
          />
        }
        ListEmptyComponent={imports.isPending ? undefined : <EmptyState title={id.import.noImports} />}
        renderItem={({ item }) => (
          <Pressable
            accessibilityRole="button"
            accessibilityLabel={`Impor ${item.bank ?? ''} ${statusText(item.status)}`}
            onPress={() => router.push({ pathname: '/import/[id]', params: { id: item.public_id } })}
            style={({ pressed }) => [styles.row, pressed ? styles.rowPressed : null]}
          >
            <View style={styles.rowMain}>
              <AppText weight="600">{item.bank ?? item.account_name ?? 'Impor'}</AppText>
              <AppText size="small" tone="muted">
                {item.account_name ? `${item.account_name} · ` : ''}
                {dateLabel(item.created_at.slice(0, 10))}
              </AppText>
              <AppText size="small" tone="muted">
                {`${item.counts.accepted} diterima · ${item.counts.pending} menunggu · ${item.counts.duplicates} duplikat`}
              </AppText>
            </View>
            <Badge label={statusText(item.status)} tone={statusTone(item.status)} />
          </Pressable>
        )}
      />

      <ModalSheet
        visible={picker}
        title={id.import.chooseAccount}
        onClose={() => {
          if (!upload.isPending) {
            discardStaged(file);
            setFile(null);
          }
          setPicker(false);
        }}
      >
        <AppText size="small" tone="muted">{file?.name}</AppText>
        {(accounts.data ?? []).map((account) => (
          <Pressable
            key={account.public_id}
            accessibilityRole="button"
            onPress={() => setAccountId(account.public_id)}
            style={[styles.option, accountId === account.public_id ? styles.optionActive : null]}
          >
            <AppText weight="600">{account.name}</AppText>
          </Pressable>
        ))}
        <Field
          label={id.import.password}
          value={password}
          onChangeText={setPassword}
          secureTextEntry
          autoCapitalize="none"
        />
        <ErrorBanner message={error} />
        <ActionButton
          title={upload.isPending ? id.import.uploading : id.import.upload}
          onPress={() => upload.mutate()}
          loading={upload.isPending}
          disabled={!accountId || !file}
        />
      </ModalSheet>
    </Screen>
  );
}

const styles = StyleSheet.create({
  header: { padding: spacing.lg, gap: spacing.md },
  list: { paddingBottom: spacing.xxl },
  row: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: spacing.md,
    paddingHorizontal: spacing.lg,
    paddingVertical: spacing.md,
    backgroundColor: colors.surface,
    borderBottomWidth: StyleSheet.hairlineWidth,
    borderBottomColor: colors.border,
  },
  rowPressed: { backgroundColor: colors.subtle },
  rowMain: { flex: 1, gap: 2 },
  option: {
    padding: spacing.md,
    borderRadius: radius.sm,
    backgroundColor: colors.surface,
  },
  optionActive: { backgroundColor: colors.brandSoft },
});
