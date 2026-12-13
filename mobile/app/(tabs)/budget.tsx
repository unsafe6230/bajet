import { useMemo, useState } from 'react';
import {
  ActivityIndicator,
  Pressable,
  RefreshControl,
  ScrollView,
  StyleSheet,
  View,
} from 'react-native';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { assign, getMonth, moveMoney } from '../../src/api/budget';
import { describeApiError } from '../../src/api/client';
import type { MonthCategory } from '../../src/api/types';
import { useApi } from '../../src/lib/api';
import { useAuth } from '../../src/lib/auth';
import { currentMonth, monthLabel, shiftMonth } from '../../src/lib/dates';
import { addWire, formatMoney, formatMoneyInput, isNegativeWire, parseAmountInput } from '../../src/lib/money';
import { queryKeys } from '../../src/lib/query';
import { id } from '../../src/i18n/id';
import { ActionButton, AppText, Card, ErrorBanner, Field, Loading, Screen } from '../../src/ui/primitives';
import { EmptyState, Money, MonthStepper, SectionHeader } from '../../src/ui/lists';
import { ModalSheet } from '../../src/ui/ModalSheet';
import { colors, radius, spacing } from '../../src/ui/theme';

const quickStep = '50000.00';

export default function BudgetScreen() {
  const { session } = useAuth();
  const api = useApi();
  const queryClient = useQueryClient();
  const [month, setMonth] = useState(currentMonth());
  const [assignTarget, setAssignTarget] = useState<MonthCategory | null>(null);
  const [moveTarget, setMoveTarget] = useState<MonthCategory | null>(null);

  const budgetId = session?.budget.public_id ?? '';
  const monthQuery = useQuery({
    queryKey: queryKeys.month(budgetId, month),
    queryFn: () => getMonth(api!, budgetId, month),
    enabled: Boolean(api && budgetId),
  });

  const categories = useMemo(
    () => monthQuery.data?.groups.flatMap((group) => group.categories) ?? [],
    [monthQuery.data],
  );

  return (
    <Screen>
      <ScrollView
        contentContainerStyle={styles.content}
        refreshControl={
          <RefreshControl
            refreshing={monthQuery.isRefetching}
            onRefresh={() => void monthQuery.refetch()}
            tintColor={colors.brand}
          />
        }
      >
        <View style={styles.top}>
          <AppText size="hero" weight="700">{id.tabs.budget}</AppText>
          {session ? <AppText tone="muted">{session.budget.name}</AppText> : null}
        </View>
        <MonthStepper
          label={monthLabel(month)}
          onPrevious={() => setMonth((value) => shiftMonth(value, -1))}
          onNext={() => setMonth((value) => shiftMonth(value, 1))}
        />
        {monthQuery.isPending ? <Loading /> : null}
        {monthQuery.error ? (
          <View style={styles.padded}>
            <ErrorBanner message={describeApiError(monthQuery.error)} />
          </View>
        ) : null}
        {monthQuery.data ? (
          <>
            <View style={styles.padded}>
              <Card style={styles.summary}>
                <View style={styles.summaryMain}>
                  <AppText size="label" tone="muted">{id.budget.notAllocated}</AppText>
                  <Money
                    amount={monthQuery.data.rta_minor}
                    size="hero"
                    weight="700"
                    numberOfLines={1}
                    adjustsFontSizeToFit
                  />
                </View>
                <View style={styles.summaryRow}>
                  <View style={styles.summaryCell}>
                    <AppText size="small" tone="muted">{id.budget.allocated}</AppText>
                    <Money amount={monthQuery.data.assigned_minor} numberOfLines={1} adjustsFontSizeToFit />
                  </View>
                  <View style={styles.summaryCell}>
                    <AppText size="small" tone="muted">{id.budget.used}</AppText>
                    <Money amount={monthQuery.data.activity_minor} numberOfLines={1} adjustsFontSizeToFit />
                  </View>
                  <View style={styles.summaryCell}>
                    <AppText size="small" tone="muted">{id.budget.overspend}</AppText>
                    <Money amount={monthQuery.data.overspend_minor} numberOfLines={1} adjustsFontSizeToFit />
                  </View>
                </View>
              </Card>
            </View>

            {monthQuery.data.groups.length === 0 ? <EmptyState title={id.budget.noBudget} /> : null}
            {monthQuery.data.groups.map((group) => (
              <View key={group.id}>
                <SectionHeader
                  title={group.name}
                  right={
                    <View style={styles.balance}>
                      <AppText size="small" tone="muted">{id.budget.left}</AppText>
                      <Money amount={totalAvailable(group.categories)} signed size="label" weight="700" />
                    </View>
                  }
                />
                {group.categories.map((category) => (
                  <CategoryRow
                    key={category.id}
                    category={category}
                    onAssign={() => setAssignTarget(category)}
                    onMove={() => setMoveTarget(category)}
                  />
                ))}
              </View>
            ))}
          </>
        ) : null}
      </ScrollView>

      {assignTarget ? (
        <AssignModal
          category={assignTarget}
          month={month}
          budgetId={budgetId}
          onClose={() => setAssignTarget(null)}
          onSaved={() => {
            void queryClient.invalidateQueries({ queryKey: queryKeys.month(budgetId, month) });
            setAssignTarget(null);
          }}
        />
      ) : null}

      {moveTarget ? (
        <MoveModal
          from={moveTarget}
          categories={categories.filter((category) => category.id !== moveTarget.id)}
          month={month}
          budgetId={budgetId}
          onClose={() => setMoveTarget(null)}
          onSaved={() => {
            void queryClient.invalidateQueries({ queryKey: queryKeys.month(budgetId, month) });
            setMoveTarget(null);
          }}
        />
      ) : null}
    </Screen>
  );
}

function totalAvailable(categories: MonthCategory[]): string {
  return categories.reduce((sum, category) => addWire(sum, category.available_minor), '0.00');
}

function CategoryRow({
  category,
  onAssign,
  onMove,
}: {
  category: MonthCategory;
  onAssign: () => void;
  onMove: () => void;
}) {
  const spent = isNegativeWire(category.activity_minor) ? 'danger' : 'muted';
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={`${category.name}, ${id.budget.left} ${formatMoney(category.available_minor)}`}
      onPress={onAssign}
      style={styles.row}
    >
      <View style={styles.rowBody}>
        <View style={styles.rowTop}>
          <AppText weight="600" numberOfLines={1} style={styles.rowName}>{category.name}</AppText>
          <View style={styles.balance}>
            <AppText size="small" tone="muted">{id.budget.left}</AppText>
            <Money amount={category.available_minor} signed weight="700" numberOfLines={1} adjustsFontSizeToFit />
          </View>
        </View>
        {category.target ? (
          <AppText size="small" tone="muted" numberOfLines={1}>
            {`Target ${formatMoney(category.target.amount_minor)}`}
          </AppText>
        ) : null}
        <AppText size="small" tone="muted" numberOfLines={1} adjustsFontSizeToFit style={styles.meta}>
          {`Dialokasikan ${formatMoney(category.assigned_minor)} · `}
          <AppText size="small" tone={spent} style={styles.meta}>
            {`Terpakai ${formatMoney(category.activity_minor)}`}
          </AppText>
        </AppText>
      </View>
      <Pressable
        accessibilityRole="button"
        accessibilityLabel={`Pindah dana dari ${category.name}`}
        hitSlop={12}
        onPress={onMove}
        style={styles.more}
      >
        <AppText tone="muted" size="title">⋯</AppText>
      </Pressable>
    </Pressable>
  );
}

function AssignModal({
  category,
  month,
  budgetId,
  onClose,
  onSaved,
}: {
  category: MonthCategory;
  month: string;
  budgetId: string;
  onClose: () => void;
  onSaved: () => void;
}) {
  const api = useApi();
  const [value, setValue] = useState(formatMoneyInput(category.assigned_minor));
  const [error, setError] = useState<string | null>(null);
  const mutation = useMutation({
    mutationFn: (amount: string) => assign(api!, budgetId, month, category.id, amount),
    onSuccess: onSaved,
    onError: (cause) => setError(describeApiError(cause)),
  });

  const save = () => {
    const amount = parseAmountInput(value);
    if (!amount) {
      setError(id.transactions.amountInvalid);
      return;
    }
    setError(null);
    mutation.mutate(amount);
  };

  return (
    <ModalSheet visible title={id.budget.assignTitle} onClose={onClose}>
      <AppText tone="muted">{category.name}</AppText>
      <Field
        label={id.budget.assignAmount}
        value={value}
        onChangeText={setValue}
        keyboardType="decimal-pad"
        autoFocus
      />
      <View style={styles.quick}>
        <Pressable
          accessibilityRole="button"
          onPress={() => setValue(formatMoneyInput(addWire(currentWire(value), `-${quickStep}`)))}
          style={styles.quickButton}
        >
          <AppText weight="600">{id.budget.quickMinus}</AppText>
        </Pressable>
        <Pressable
          accessibilityRole="button"
          onPress={() => setValue(formatMoneyInput(addWire(currentWire(value), quickStep)))}
          style={styles.quickButton}
        >
          <AppText weight="600">{id.budget.quickPlus}</AppText>
        </Pressable>
      </View>
      <ErrorBanner message={error} />
      <ActionButton title={id.common.save} onPress={save} loading={mutation.isPending} />
    </ModalSheet>
  );
}

function currentWire(text: string): string {
  return parseAmountInput(text) ?? '0.00';
}

function MoveModal({
  from,
  categories,
  month,
  budgetId,
  onClose,
  onSaved,
}: {
  from: MonthCategory;
  categories: MonthCategory[];
  month: string;
  budgetId: string;
  onClose: () => void;
  onSaved: () => void;
}) {
  const api = useApi();
  const [toId, setToId] = useState<string | null>(null);
  const [value, setValue] = useState('');
  const [error, setError] = useState<string | null>(null);
  const mutation = useMutation({
    mutationFn: (amount: string) => moveMoney(api!, budgetId, month, from.id, toId!, amount),
    onSuccess: onSaved,
    onError: (cause) => setError(describeApiError(cause)),
  });

  const save = () => {
    const amount = parseAmountInput(value);
    if (!toId) {
      setError('Pilih pos tujuan.');
      return;
    }
    if (!amount) {
      setError(id.transactions.amountInvalid);
      return;
    }
    setError(null);
    mutation.mutate(amount);
  };

  return (
    <ModalSheet visible title={id.budget.moveTitle} onClose={onClose}>
      <AppText tone="muted">{`${id.budget.moveFrom}: ${from.name}`}</AppText>
      <AppText size="label" weight="600">{id.budget.moveTo}</AppText>
      <ScrollView style={styles.optionList} nestedScrollEnabled>
        {categories.map((category) => (
          <Pressable
            key={category.id}
            accessibilityRole="button"
            onPress={() => setToId(category.id)}
            style={[styles.option, toId === category.id ? styles.optionActive : null]}
          >
            <AppText>{`${category.name} · ${formatMoney(category.available_minor)}`}</AppText>
          </Pressable>
        ))}
      </ScrollView>
      <Field
        label={id.budget.moveAmount}
        value={value}
        onChangeText={setValue}
        keyboardType="decimal-pad"
      />
      <ErrorBanner message={error} />
      <ActionButton title={id.budget.moveAction} onPress={save} loading={mutation.isPending} />
    </ModalSheet>
  );
}

const styles = StyleSheet.create({
  content: { paddingBottom: spacing.xxl },
  top: { paddingHorizontal: spacing.lg, paddingTop: spacing.lg, gap: spacing.xs },
  padded: { paddingHorizontal: spacing.lg, paddingTop: spacing.md },
  summary: { gap: spacing.lg },
  summaryMain: { gap: spacing.xs },
  summaryRow: { flexDirection: 'row', gap: spacing.lg },
  summaryCell: { flex: 1, gap: spacing.xs },
  row: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: spacing.sm,
    paddingLeft: spacing.lg,
    paddingRight: spacing.sm,
    paddingVertical: spacing.md,
    backgroundColor: colors.surface,
    borderBottomWidth: StyleSheet.hairlineWidth,
    borderBottomColor: colors.border,
  },
  rowBody: { flex: 1, gap: 2 },
  rowTop: { flexDirection: 'row', alignItems: 'center', gap: spacing.sm },
  rowName: { flex: 1 },
  balance: { flexDirection: 'row', alignItems: 'baseline', gap: spacing.xs },
  meta: { fontVariant: ['tabular-nums'], textAlign: 'right' },
  more: {
    width: 36,
    height: 44,
    alignItems: 'center',
    justifyContent: 'center',
    borderRadius: radius.sm,
  },
  quick: { flexDirection: 'row', gap: spacing.sm },
  quickButton: {
    flex: 1,
    minHeight: 44,
    alignItems: 'center',
    justifyContent: 'center',
    borderRadius: radius.sm,
    backgroundColor: colors.subtle,
  },
  optionList: { maxHeight: 240 },
  option: {
    padding: spacing.md,
    borderRadius: radius.sm,
    backgroundColor: colors.surface,
    marginBottom: spacing.xs,
  },
  optionActive: { backgroundColor: colors.brandSoft },
});
