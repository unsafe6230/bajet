import { useEffect, useMemo, useState } from 'react';
import {
  FlatList,
  Pressable,
  RefreshControl,
  StyleSheet,
  TextInput,
  View,
} from 'react-native';
import { useInfiniteQuery, useQuery } from '@tanstack/react-query';
import { useRouter } from 'expo-router';
import { describeApiError } from '../../src/api/client';
import { listAccounts, listCategories, listPayees, listTransactions } from '../../src/api/transactions';
import type { Transaction } from '../../src/api/types';
import { useApi } from '../../src/lib/api';
import { useAuth } from '../../src/lib/auth';
import { currentMonth, monthLabel, shiftMonth } from '../../src/lib/dates';
import { queryKeys } from '../../src/lib/query';
import { mergeTransactionPages } from '../../src/lib/transaction-filter';
import { id } from '../../src/i18n/id';
import { AppText, ErrorBanner, Loading, Screen } from '../../src/ui/primitives';
import { EmptyState, Money, MonthStepper } from '../../src/ui/lists';
import { colors, radius, spacing } from '../../src/ui/theme';

export default function TransactionsScreen() {
  const router = useRouter();
  const { session } = useAuth();
  const api = useApi();
  const budgetId = session?.budget.public_id ?? '';
  const [month, setMonth] = useState(currentMonth());
  const [search, setSearch] = useState('');
  const [debounced, setDebounced] = useState('');

  useEffect(() => {
    const timer = setTimeout(() => setDebounced(search), 350);
    return () => clearTimeout(timer);
  }, [search]);

  const reference = useQuery({
    queryKey: ['reference', budgetId],
    queryFn: async () => {
      const [accounts, categories, payees] = await Promise.all([
        listAccounts(api!, budgetId),
        listCategories(api!, budgetId),
        listPayees(api!, budgetId),
      ]);
      return { accounts, categories, payees };
    },
    enabled: Boolean(api && budgetId),
  });

  const transactions = useInfiniteQuery({
    queryKey: queryKeys.transactions(budgetId, month, debounced),
    queryFn: ({ pageParam }) =>
      listTransactions(api!, budgetId, { month, q: debounced, page: pageParam, perPage: 50 }),
    initialPageParam: 1,
    getNextPageParam: (last) => (last.page.has_next ? last.page.page + 1 : undefined),
    enabled: Boolean(api && budgetId),
  });

  const names = useMemo(() => {
    const account = new Map(reference.data?.accounts.map((item) => [item.public_id, item.name]) ?? []);
    const category = new Map(reference.data?.categories.map((item) => [item.public_id, item.name]) ?? []);
    const payee = new Map(reference.data?.payees.map((item) => [item.public_id, item.name]) ?? []);
    return { account, category, payee };
  }, [reference.data]);

  const rows = mergeTransactionPages(transactions.data?.pages);

  return (
    <Screen>
      <View style={styles.header}>
        <AppText size="hero" weight="700">{id.transactions.title}</AppText>
        <MonthStepper
          label={monthLabel(month)}
          onPrevious={() => setMonth((value) => shiftMonth(value, -1))}
          onNext={() => setMonth((value) => shiftMonth(value, 1))}
        />
        <TextInput
          value={search}
          onChangeText={setSearch}
          placeholder={id.transactions.searchPlaceholder}
          placeholderTextColor={colors.muted}
          style={styles.search}
          autoCorrect={false}
          returnKeyType="search"
        />
        <AppText size="small" tone="muted">{id.transactions.onlyWeb}</AppText>
      </View>
      {transactions.isPending ? <Loading /> : null}
      {transactions.error ? (
        <View style={styles.padded}>
          <ErrorBanner message={describeApiError(transactions.error)} />
        </View>
      ) : null}
      <FlatList
        data={rows}
        keyExtractor={(item) => item.public_id}
        contentContainerStyle={styles.list}
        refreshControl={
          <RefreshControl
            refreshing={transactions.isRefetching}
            onRefresh={() => void transactions.refetch()}
            tintColor={colors.brand}
          />
        }
        onEndReachedThreshold={0.4}
        onEndReached={() => {
          if (transactions.hasNextPage && !transactions.isFetchingNextPage) {
            void transactions.fetchNextPage();
          }
        }}
        ListEmptyComponent={
          transactions.isPending ? undefined : <EmptyState title={id.transactions.noTransactions} />
        }
        renderItem={({ item }) => (
          <TransactionRow
            item={item}
            account={names.account.get(item.account_public_id) ?? '—'}
            category={item.category_public_id ? names.category.get(item.category_public_id) ?? '—' : '—'}
            payee={item.payee_public_id ? names.payee.get(item.payee_public_id) ?? '—' : '—'}
          />
        )}
        ListFooterComponent={transactions.isFetchingNextPage ? <Loading /> : undefined}
      />
      <Pressable
        accessibilityRole="button"
        accessibilityLabel={id.transactions.newTitle}
        onPress={() => router.push('/transaction/new')}
        style={({ pressed }) => [styles.fab, pressed ? styles.fabPressed : null]}
      >
        <AppText size="hero" weight="700" tone="white">+</AppText>
      </Pressable>
    </Screen>
  );
}

function TransactionRow({
  item,
  account,
  category,
  payee,
}: {
  item: Transaction;
  account: string;
  category: string;
  payee: string;
}) {
  return (
    <View style={styles.row}>
      <View style={styles.rowMain}>
        <AppText weight="600" numberOfLines={1}>{payee}</AppText>
        <AppText size="small" tone="muted" numberOfLines={1}>
          {`${item.occurred_on} · ${category} · ${account}`}
        </AppText>
        {item.memo ? <AppText size="small" tone="muted" numberOfLines={1}>{item.memo}</AppText> : null}
      </View>
      <Money amount={item.amount} tone={item.amount.startsWith('-') ? 'text' : 'success'} />
    </View>
  );
}

const styles = StyleSheet.create({
  header: { paddingHorizontal: spacing.lg, paddingTop: spacing.lg, gap: spacing.md },
  search: {
    minHeight: 44,
    borderRadius: radius.md,
    borderWidth: StyleSheet.hairlineWidth,
    borderColor: colors.border,
    backgroundColor: colors.surface,
    paddingHorizontal: spacing.md,
    color: colors.text,
  },
  padded: { padding: spacing.lg },
  list: { paddingBottom: 120 },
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
  rowMain: { flex: 1, gap: 2 },
  fab: {
    position: 'absolute',
    right: spacing.lg,
    bottom: spacing.xl,
    width: 56,
    height: 56,
    borderRadius: radius.pill,
    backgroundColor: colors.brand,
    alignItems: 'center',
    justifyContent: 'center',
    elevation: 4,
  },
  fabPressed: { backgroundColor: colors.brandDark },
});
