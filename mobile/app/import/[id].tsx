import { useMemo, useState } from 'react';
import {
  Alert,
  FlatList,
  Pressable,
  RefreshControl,
  StyleSheet,
  View,
} from 'react-native';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useLocalSearchParams, useRouter } from 'expo-router';
import { describeApiError } from '../../src/api/client';
import {
  commitImport,
  getImport,
  listImportRows,
  retryImport,
  updateRows,
  type RowChange,
} from '../../src/api/imports';
import { listCategories } from '../../src/api/transactions';
import type { ImportRow, ImportSummary } from '../../src/api/types';
import { useApi } from '../../src/lib/api';
import { useAuth } from '../../src/lib/auth';
import { dateLabel } from '../../src/lib/dates';
import { formatMoney } from '../../src/lib/money';
import { useParsingPoll } from '../../src/lib/polling';
import { queryKeys } from '../../src/lib/query';
import { id, statusText } from '../../src/i18n/id';
import { ActionButton, AppText, Card, ErrorBanner, Field, Loading, Screen } from '../../src/ui/primitives';
import { Badge, Money } from '../../src/ui/lists';
import { ModalSheet } from '../../src/ui/ModalSheet';
import { colors, radius, spacing } from '../../src/ui/theme';

export default function ImportDetailScreen() {
  const router = useRouter();
  const params = useLocalSearchParams<{ id: string | string[] }>();
  const importId = Array.isArray(params.id) ? params.id[0]! : params.id;
  const queryClient = useQueryClient();
  const { session } = useAuth();
  const api = useApi();
  const budgetId = session?.budget.public_id ?? '';
  const [categoryRow, setCategoryRow] = useState<ImportRow | null>(null);
  const [retryOpen, setRetryOpen] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [result, setResult] = useState<string | null>(null);

  const detail = useQuery({
    queryKey: queryKeys.importDetail(budgetId, importId),
    queryFn: () => getImport(api!, importId),
    enabled: Boolean(api && importId),
  });
  const rows = useQuery({
    queryKey: [...queryKeys.importDetail(budgetId, importId), 'rows'],
    queryFn: () => listImportRows(api!, importId),
    enabled: Boolean(api && importId),
  });
  const categories = useQuery({
    queryKey: queryKeys.categories(budgetId),
    queryFn: () => listCategories(api!, budgetId),
    enabled: Boolean(api && budgetId),
  });

  const hasParsing = detail.data?.status === 'parsing';
  useParsingPoll(() => {
    void detail.refetch();
    void rows.refetch();
  }, hasParsing);

  const invalidate = () => {
    void queryClient.invalidateQueries({ queryKey: queryKeys.importDetail(budgetId, importId) });
    void queryClient.invalidateQueries({ queryKey: queryKeys.imports(budgetId) });
  };

  const change = useMutation({
    mutationFn: (changes: RowChange[]) => updateRows(api!, importId, changes),
    onSuccess: () => {
      setError(null);
      invalidate();
    },
    onError: (cause) => setError(describeApiError(cause)),
  });

  const commit = useMutation({
    mutationFn: () => commitImport(api!, importId, false),
    onSuccess: (data) => {
      setResult(id.import.commitResult(data.imported, data.skipped));
      setError(null);
      invalidate();
      void queryClient.invalidateQueries({ queryKey: ['transactions', budgetId] });
    },
    onError: (cause) => setError(describeApiError(cause)),
  });

  const retry = useMutation({
    mutationFn: (password: string) => retryImport(api!, importId, password),
    onSuccess: () => {
      setRetryOpen(false);
      setError(null);
      invalidate();
    },
    onError: (cause) => setError(describeApiError(cause)),
  });

  const pendingRows = useMemo(
    () => (rows.data?.items ?? []).filter((row) => row.status === 'pending'),
    [rows.data],
  );
  const duplicateRows = useMemo(
    () => pendingRows.filter((row) => row.duplicate_of_transaction_id),
    [pendingRows],
  );

  const rowList = rows.data?.items ?? [];

  return (
    <Screen>
      <View style={styles.header}>
        <View style={styles.headerRow}>
          <Pressable accessibilityRole="button" accessibilityLabel="Kembali" onPress={() => router.back()} style={styles.back}>
            <AppText size="title" tone="brand">‹</AppText>
          </Pressable>
          <AppText size="title" weight="700">{id.import.detailTitle}</AppText>
          <View style={styles.back} />
        </View>
      </View>

      {detail.isPending ? <Loading /> : null}
      {detail.error ? <View style={styles.padded}><ErrorBanner message={describeApiError(detail.error)} /></View> : null}

      <FlatList
        data={rowList}
        keyExtractor={(item) => String(item.line_no)}
        contentContainerStyle={styles.list}
        refreshControl={
          <RefreshControl
            refreshing={detail.isRefetching || rows.isRefetching}
            onRefresh={() => {
              void detail.refetch();
              void rows.refetch();
            }}
            tintColor={colors.brand}
          />
        }
        ListHeaderComponent={
          detail.data ? (
            <View style={styles.summary}>
              <SummaryCard item={detail.data} />
              {detail.data.status === 'parsing' ? (
                <View style={styles.banner}>
                  <AppText tone="muted">{id.import.statusParsing}…</AppText>
                </View>
              ) : null}
              {detail.data.status === 'failed' ? (
                <View style={styles.failed}>
                  <AppText weight="700" tone="danger">{id.import.statusFailed}</AppText>
                  <AppText size="small" tone="muted">
                    {`${id.import.failedDetail}: ${detail.data.error_code ?? '—'}`}
                  </AppText>
                  {detail.data.error_detail ? (
                    <AppText size="small" tone="muted">{detail.data.error_detail}</AppText>
                  ) : null}
                  <ActionButton title={id.common.retry} onPress={() => setRetryOpen(true)} />
                </View>
              ) : null}
              {error ? <ErrorBanner message={error} /> : null}
              {result ? <View style={styles.success}><AppText tone="success">{result}</AppText></View> : null}
              {detail.data.status === 'needs_review' ? (
                <View style={styles.actions}>
                  <ActionButton
                    title={id.import.acceptAll}
                    onPress={() =>
                      change.mutate(
                        pendingRows.map((row) => ({ line_no: row.line_no, status: 'accepted' as const })),
                      )
                    }
                    disabled={pendingRows.length === 0 || change.isPending}
                  />
                  <ActionButton
                    title={id.import.skipDuplicates}
                    variant="ghost"
                    onPress={() =>
                      change.mutate(
                        duplicateRows.map((row) => ({ line_no: row.line_no, status: 'skipped' as const })),
                      )
                    }
                    disabled={duplicateRows.length === 0 || change.isPending}
                  />
                  <ActionButton
                    title={commit.isPending ? id.import.committing : id.import.commit}
                    onPress={() => commit.mutate()}
                    loading={commit.isPending}
                    disabled={change.isPending}
                  />
                </View>
              ) : null}
            </View>
          ) : undefined
        }
        ListEmptyComponent={undefined}
        renderItem={({ item }) => (
          <RowItem
            row={item}
            editable={detail.data?.status === 'needs_review'}
            busy={change.isPending}
            onToggle={() =>
              change.mutate([
                { line_no: item.line_no, status: item.status === 'accepted' ? 'skipped' : 'accepted' },
              ])
            }
            onCategory={() => setCategoryRow(item)}
          />
        )}
      />

      <ModalSheet visible={Boolean(categoryRow)} title={id.import.choice} onClose={() => setCategoryRow(null)}>
        {(categories.data ?? []).map((category) => (
          <Pressable
            key={category.public_id}
            accessibilityRole="button"
            onPress={() => {
              if (categoryRow) {
                change.mutate([
                  { line_no: categoryRow.line_no, status: 'accepted', category_id: category.public_id },
                ]);
              }
              setCategoryRow(null);
            }}
            style={styles.option}
          >
            <AppText>{`${category.group_name} · ${category.name}`}</AppText>
          </Pressable>
        ))}
      </ModalSheet>

      <RetryModal
        visible={retryOpen}
        onClose={() => setRetryOpen(false)}
        onSubmit={(password) => retry.mutate(password)}
        loading={retry.isPending}
      />
    </Screen>
  );
}

function SummaryCard({ item }: { item: ImportSummary }) {
  const period =
    item.period_start && item.period_end
      ? `${dateLabel(item.period_start)} – ${dateLabel(item.period_end)}`
      : '—';
  return (
    <Card style={styles.summaryCard}>
      <View style={styles.summaryTop}>
        <View>
          <AppText weight="700">{item.bank ? item.bank.toUpperCase() : id.import.bank}</AppText>
          <AppText size="small" tone="muted">{item.account_name ?? item.account_number ?? '—'}</AppText>
        </View>
        <Badge label={statusText(item.status)} />
      </View>
      <AppText size="small" tone="muted">{`${id.import.period}: ${period}`}</AppText>
      {item.status === 'committed' ? (
        <AppText size="small" tone="muted">
          {`${id.import.accepted} ${item.counts.accepted} · ${id.import.skipped} ${item.counts.skipped} · ${id.import.duplicate} ${item.counts.duplicates}`}
        </AppText>
      ) : null}
      <View style={styles.summaryRow}>
        <View style={[styles.summaryCell, styles.summaryCellWide]}>
          <AppText size="small" tone="muted">{id.import.balance}</AppText>
          <Money
            amount={item.closing ?? item.opening ?? '0.00'}
            numberOfLines={1}
            adjustsFontSizeToFit
          />
        </View>
        <View style={styles.summaryCell}>
          <AppText size="small" tone="muted">{id.import.rows}</AppText>
          <AppText weight="600">{`${item.row_count}`}</AppText>
        </View>
        <View style={styles.summaryCell}>
          <AppText size="small" tone="muted">{id.import.accepted}</AppText>
          <AppText weight="600">{`${item.counts.accepted}`}</AppText>
        </View>
      </View>
    </Card>
  );
}

function RowItem({
  row,
  editable,
  busy,
  onToggle,
  onCategory,
}: {
  row: ImportRow;
  editable: boolean;
  busy: boolean;
  onToggle: () => void;
  onCategory: () => void;
}) {
  const status = row.status === 'accepted' ? 'success' : row.status === 'skipped' ? 'muted' : 'warning';
  const toggleLabel = row.status === 'accepted' ? id.import.skip : id.import.accept;
  return (
    <View style={styles.row}>
      <View style={styles.rowTop}>
        <View style={styles.rowMain}>
          <AppText weight="600" numberOfLines={1}>{row.payee || row.description || 'Tanpa keterangan'}</AppText>
          <AppText size="small" tone="muted" numberOfLines={1}>
            {`${row.posted_at} · ${row.description}`}
          </AppText>
        </View>
        <Money amount={row.amount} />
      </View>
      <View style={styles.rowMeta}>
        <Badge label={row.status === 'accepted' ? id.import.accepted : row.status === 'skipped' ? id.import.skipped : id.import.pending} tone={status} />
        {row.duplicate_of_transaction_id ? <Badge label={id.import.duplicate} tone="danger" /> : null}
        {row.category_id ? <AppText size="small" tone="muted">Pos dipilih</AppText> : null}
      </View>
      {editable ? (
        <View style={styles.rowActions}>
          <SmallButton label={toggleLabel} onPress={onToggle} disabled={busy} />
          <SmallButton label={id.transactions.category} onPress={onCategory} disabled={busy} />
        </View>
      ) : null}
    </View>
  );
}

function SmallButton({ label, onPress, disabled }: { label: string; onPress: () => void; disabled: boolean }) {
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={label}
      disabled={disabled}
      onPress={onPress}
      style={[styles.smallButton, disabled ? styles.smallButtonDisabled : null]}
    >
      <AppText size="small" weight="600">{label}</AppText>
    </Pressable>
  );
}

function RetryModal({
  visible,
  onClose,
  onSubmit,
  loading,
}: {
  visible: boolean;
  onClose: () => void;
  onSubmit: (password: string) => void;
  loading: boolean;
}) {
  const [password, setPassword] = useState('');
  return (
    <ModalSheet visible={visible} title={id.import.retryTitle} onClose={onClose}>
      <Field label={id.import.password} value={password} onChangeText={setPassword} secureTextEntry autoCapitalize="none" />
      <ActionButton title={id.common.retry} onPress={() => onSubmit(password)} loading={loading} />
    </ModalSheet>
  );
}

const styles = StyleSheet.create({
  header: { paddingHorizontal: spacing.lg, paddingTop: spacing.md },
  headerRow: { flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between' },
  back: { width: 44, height: 44, alignItems: 'center', justifyContent: 'center' },
  padded: { padding: spacing.lg },
  list: { paddingBottom: spacing.xxl },
  summary: { padding: spacing.lg, gap: spacing.md },
  summaryCard: { gap: spacing.sm },
  summaryTop: { flexDirection: 'row', justifyContent: 'space-between', alignItems: 'flex-start' },
  summaryRow: { flexDirection: 'row', gap: spacing.lg, paddingTop: spacing.sm },
  summaryCell: { flex: 1, gap: 2 },
  summaryCellWide: { flex: 1.6 },
  banner: { padding: spacing.md, backgroundColor: colors.warningSoft, borderRadius: radius.sm },
  failed: { padding: spacing.md, backgroundColor: colors.dangerSoft, borderRadius: radius.sm, gap: spacing.sm },
  success: { padding: spacing.md, backgroundColor: colors.successSoft, borderRadius: radius.sm },
  actions: { gap: spacing.sm },
  row: {
    backgroundColor: colors.surface,
    borderBottomWidth: StyleSheet.hairlineWidth,
    borderBottomColor: colors.border,
    paddingHorizontal: spacing.lg,
    paddingVertical: spacing.md,
    gap: spacing.sm,
  },
  rowTop: { flexDirection: 'row', alignItems: 'flex-start', gap: spacing.md },
  rowMain: { flex: 1, gap: 2 },
  rowMeta: { flexDirection: 'row', alignItems: 'center', gap: spacing.sm },
  rowActions: { flexDirection: 'row', gap: spacing.sm },
  smallButton: {
    flex: 1,
    minHeight: 44,
    alignItems: 'center',
    justifyContent: 'center',
    paddingHorizontal: spacing.md,
    borderRadius: radius.sm,
    backgroundColor: colors.subtle,
  },
  smallButtonDisabled: { opacity: 0.4 },
  option: {
    padding: spacing.md,
    borderRadius: radius.sm,
    backgroundColor: colors.surface,
  },
});
