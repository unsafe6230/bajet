import { useMemo, useState } from 'react';
import {
  KeyboardAvoidingView,
  Platform,
  Pressable,
  ScrollView,
  StyleSheet,
  View,
} from 'react-native';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useRouter } from 'expo-router';
import { describeApiError } from '../../src/api/client';
import { createTransaction, listAccounts, listCategories, listPayees } from '../../src/api/transactions';
import type { Account, Category, Payee } from '../../src/api/types';
import { useApi } from '../../src/lib/api';
import { useAuth } from '../../src/lib/auth';
import { localDateISO } from '../../src/lib/dates';
import { editableToWire, formatMoney } from '../../src/lib/money';
import { id } from '../../src/i18n/id';
import { ActionButton, AppText, ErrorBanner, Field, Loading, Screen, SelectField } from '../../src/ui/primitives';
import { Money } from '../../src/ui/lists';
import { ModalSheet } from '../../src/ui/ModalSheet';
import { colors, radius, spacing } from '../../src/ui/theme';

type Direction = 'out' | 'in';

export default function NewTransactionScreen() {
  const router = useRouter();
  const queryClient = useQueryClient();
  const { session } = useAuth();
  const api = useApi();
  const budgetId = session?.budget.public_id ?? '';
  const [direction, setDirection] = useState<Direction>('out');
  const [accountId, setAccountId] = useState<string | null>(null);
  const [categoryId, setCategoryId] = useState<string | null>(null);
  const [payeeName, setPayeeName] = useState('');
  const [amount, setAmount] = useState('');
  const [memo, setMemo] = useState('');
  const [occurredOn, setOccurredOn] = useState(localDateISO());
  const [error, setError] = useState<string | null>(null);
  const [picker, setPicker] = useState<'account' | 'category' | null>(null);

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

  const accounts = reference.data?.accounts ?? [];
  const categories = reference.data?.categories ?? [];
  const payees = reference.data?.payees ?? [];
  const selectedAccount = accountId ?? accounts[0]?.public_id ?? null;
  const account = accounts.find((item) => item.public_id === selectedAccount);
  const category = categories.find((item) => item.public_id === categoryId);

  const suggestions = useMemo(() => {
    const query = payeeName.trim().toLowerCase();
    if (!query) return payees.slice(0, 5);
    return payees.filter((item) => item.name.toLowerCase().includes(query)).slice(0, 5);
  }, [payees, payeeName]);

  const mutation = useMutation({
    mutationFn: (wire: string) =>
      createTransaction(api!, budgetId, payees, {
        accountId: selectedAccount!,
        payeeName,
        categoryId,
        occurredOn,
        amount: wire,
        memo,
        state: 'cleared',
      }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['transactions', budgetId] });
      void queryClient.invalidateQueries({ queryKey: ['reference', budgetId] });
      router.back();
    },
    onError: (cause) => setError(describeApiError(cause)),
  });

  const save = () => {
    if (!selectedAccount) {
      setError(id.transactions.accountRequired);
      return;
    }
    const wire = editableToWire(amount, direction);
    if (!wire) {
      setError(id.transactions.amountInvalid);
      return;
    }
    setError(null);
    mutation.mutate(wire);
  };

  if (reference.isPending) {
    return (
      <Screen>
        <Header onBack={() => router.back()} />
        <Loading />
      </Screen>
    );
  }

  return (
    <Screen>
      <KeyboardAvoidingView style={styles.flex} behavior={Platform.OS === 'ios' ? 'padding' : undefined}>
        <ScrollView contentContainerStyle={styles.content} keyboardShouldPersistTaps="handled">
          <Header onBack={() => router.back()} />
          <View style={styles.segment}>
            {(['out', 'in'] as Direction[]).map((value) => (
              <Pressable
                key={value}
                accessibilityRole="button"
                accessibilityState={{ selected: direction === value }}
                onPress={() => setDirection(value)}
                style={[styles.segmentItem, direction === value ? styles.segmentActive : null]}
              >
                <AppText weight="600" tone={direction === value ? 'white' : 'text'}>
                  {value === 'out' ? id.transactions.outgoing : id.transactions.incoming}
                </AppText>
              </Pressable>
            ))}
          </View>

          <SelectField
            label={id.transactions.account}
            value={account?.name}
            placeholder={id.transactions.chooseAccount}
            onPress={() => setPicker('account')}
          />
          <Field
            label={id.transactions.date}
            value={occurredOn}
            onChangeText={setOccurredOn}
            autoCapitalize="none"
            placeholder="YYYY-MM-DD"
          />
          <Field
            label={id.transactions.payee}
            value={payeeName}
            onChangeText={setPayeeName}
            placeholder={id.transactions.payeePlaceholder}
            autoCorrect={false}
          />
          {suggestions.length > 0 ? (
            <View style={styles.suggestions}>
              {suggestions.map((item: Payee) => (
                <Pressable
                  key={item.public_id}
                  accessibilityRole="button"
                  onPress={() => {
                    setPayeeName(item.name);
                    if (item.last_category_public_id) setCategoryId(item.last_category_public_id);
                  }}
                  style={styles.chip}
                >
                  <AppText size="small">{item.name}</AppText>
                </Pressable>
              ))}
            </View>
          ) : null}
          <SelectField
            label={id.transactions.category}
            value={category?.name}
            placeholder={id.transactions.chooseCategory}
            onPress={() => setPicker('category')}
          />
          <Field
            label={id.transactions.amount}
            value={amount}
            onChangeText={setAmount}
            keyboardType="decimal-pad"
            placeholder="0"
            style={styles.amount}
          />
          <Field
            label={id.transactions.memo}
            value={memo}
            onChangeText={setMemo}
            multiline
          />
          <ErrorBanner message={error ?? (reference.error ? describeApiError(reference.error) : null)} />
          <ActionButton
            title={id.transactions.save}
            onPress={save}
            loading={mutation.isPending}
            accessibilityLabel={id.transactions.save}
          />
        </ScrollView>
      </KeyboardAvoidingView>

      <OptionModal
        visible={picker === 'account'}
        title={id.transactions.chooseAccount}
        options={accounts.map((item: Account) => ({
          id: item.public_id,
          label: item.name,
          hint: formatMoney(item.balance),
        }))}
        onSelect={(value) => {
          setAccountId(value);
          setPicker(null);
        }}
        onClose={() => setPicker(null)}
      />
      <OptionModal
        visible={picker === 'category'}
        title={id.transactions.chooseCategory}
        options={[
          { id: '', label: id.transactions.noCategory },
          ...categories.map((item: Category) => ({
            id: item.public_id,
            label: item.name,
            hint: item.group_name,
          })),
        ]}
        onSelect={(value) => {
          setCategoryId(value || null);
          setPicker(null);
        }}
        onClose={() => setPicker(null)}
      />
    </Screen>
  );
}

function Header({ onBack }: { onBack: () => void }) {
  return (
    <View style={styles.header}>
      <Pressable accessibilityRole="button" accessibilityLabel="Kembali" onPress={onBack} style={styles.back}>
        <AppText size="title" tone="brand">‹</AppText>
      </Pressable>
      <AppText size="title" weight="700">{id.transactions.newTitle}</AppText>
      <View style={styles.back} />
    </View>
  );
}

function OptionModal({
  visible,
  title,
  options,
  onSelect,
  onClose,
}: {
  visible: boolean;
  title: string;
  options: Array<{ id: string; label: string; hint?: string }>;
  onSelect: (id: string) => void;
  onClose: () => void;
}) {
  return (
    <ModalSheet visible={visible} title={title} onClose={onClose}>
      {options.map((option) => (
        <Pressable
          key={option.id || 'none'}
          accessibilityRole="button"
          onPress={() => onSelect(option.id)}
          style={styles.option}
        >
          <AppText weight="600">{option.label}</AppText>
          {option.hint ? <AppText size="small" tone="muted">{option.hint}</AppText> : null}
        </Pressable>
      ))}
    </ModalSheet>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  content: { padding: spacing.lg, gap: spacing.md, paddingBottom: spacing.xxl },
  header: { flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between' },
  back: { width: 44, height: 44, alignItems: 'center', justifyContent: 'center' },
  segment: {
    flexDirection: 'row',
    backgroundColor: colors.subtle,
    borderRadius: radius.md,
    padding: spacing.xs,
    gap: spacing.xs,
  },
  segmentItem: {
    flex: 1,
    minHeight: 44,
    borderRadius: radius.sm,
    alignItems: 'center',
    justifyContent: 'center',
  },
  segmentActive: { backgroundColor: colors.brand },
  suggestions: { flexDirection: 'row', flexWrap: 'wrap', gap: spacing.xs },
  chip: {
    paddingHorizontal: spacing.md,
    paddingVertical: spacing.sm,
    borderRadius: radius.pill,
    backgroundColor: colors.surface,
    borderWidth: StyleSheet.hairlineWidth,
    borderColor: colors.border,
  },
  amount: { fontSize: 24, fontWeight: '700' },
  option: {
    padding: spacing.md,
    borderRadius: radius.sm,
    backgroundColor: colors.surface,
    gap: 2,
  },
});
