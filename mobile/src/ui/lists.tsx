import type { ReactNode } from 'react';
import { Pressable, StyleSheet, View } from 'react-native';
import { formatMoney, isNegativeWire, isZeroWire } from '../lib/money';
import { colors, font, radius, spacing } from './theme';
import { AppText } from './primitives';

export function SectionHeader({ title, right }: { title: string; right?: ReactNode }) {
  return (
    <View style={styles.sectionHeader}>
      <AppText size="label" weight="700" tone="muted">{title.toUpperCase()}</AppText>
      {right}
    </View>
  );
}

export function Money({
  amount,
  size = 'body',
  tone,
  weight = '600',
  numberOfLines,
  adjustsFontSizeToFit,
  signed = false,
}: {
  amount: string;
  size?: 'small' | 'body' | 'label' | 'title' | 'hero';
  tone?: 'text' | 'danger' | 'success' | 'muted' | 'brand';
  weight?: '400' | '500' | '600' | '700';
  numberOfLines?: number;
  adjustsFontSizeToFit?: boolean;
  signed?: boolean;
}) {
  const resolved =
    tone ?? (signed ? signedTone(amount) : isNegativeWire(amount) ? 'danger' : 'text');
  return (
    <AppText
      size={size}
      tone={resolved}
      weight={weight}
      numberOfLines={numberOfLines}
      adjustsFontSizeToFit={adjustsFontSizeToFit}
      style={styles.money}
    >
      {formatMoney(amount)}
    </AppText>
  );
}

function signedTone(amount: string): 'success' | 'danger' | 'muted' {
  if (isZeroWire(amount)) return 'muted';
  return isNegativeWire(amount) ? 'danger' : 'success';
}

export function ListRow({
  title,
  subtitle,
  right,
  onPress,
  onLongPress,
  accessibilityLabel,
}: {
  title: string;
  subtitle?: string;
  right?: ReactNode;
  onPress?: () => void;
  onLongPress?: () => void;
  accessibilityLabel?: string;
}) {
  return (
    <Pressable
      accessibilityRole={onPress ? 'button' : undefined}
      accessibilityLabel={accessibilityLabel ?? title}
      onPress={onPress}
      onLongPress={onLongPress}
      style={({ pressed }) => [styles.row, pressed && onPress ? styles.rowPressed : null]}
    >
      <View style={styles.rowText}>
        <AppText weight="600" numberOfLines={1}>{title}</AppText>
        {subtitle ? <AppText size="small" tone="muted" numberOfLines={1}>{subtitle}</AppText> : null}
      </View>
      {right ? <View style={styles.rowRight}>{right}</View> : null}
    </Pressable>
  );
}

export function Badge({
  label,
  tone = 'muted',
}: {
  label: string;
  tone?: 'muted' | 'success' | 'warning' | 'danger' | 'brand';
}) {
  const palette = {
    muted: [colors.subtle, colors.muted],
    success: [colors.successSoft, colors.success],
    warning: [colors.warningSoft, colors.warning],
    danger: [colors.dangerSoft, colors.danger],
    brand: [colors.brandSoft, colors.brand],
  } as const;
  const [background, color] = palette[tone];
  return (
    <View style={[styles.badge, { backgroundColor: background }]}>
      <AppText size="small" weight="600" style={{ color }}>{label}</AppText>
    </View>
  );
}

export function EmptyState({ title }: { title: string }) {
  return (
    <View style={styles.empty}>
      <AppText tone="muted">{title}</AppText>
    </View>
  );
}

export function MonthStepper({
  label,
  onPrevious,
  onNext,
}: {
  label: string;
  onPrevious: () => void;
  onNext: () => void;
}) {
  return (
    <View style={styles.stepper}>
      <Pressable accessibilityRole="button" accessibilityLabel="Bulan sebelumnya" onPress={onPrevious} style={styles.stepperButton}>
        <AppText size="title" tone="brand">‹</AppText>
      </Pressable>
      <AppText size="title" weight="700">{label}</AppText>
      <Pressable accessibilityRole="button" accessibilityLabel="Bulan berikutnya" onPress={onNext} style={styles.stepperButton}>
        <AppText size="title" tone="brand">›</AppText>
      </Pressable>
    </View>
  );
}

const styles = StyleSheet.create({
  sectionHeader: {
    paddingHorizontal: spacing.lg,
    paddingTop: spacing.lg,
    paddingBottom: spacing.sm,
    flexDirection: 'row',
    justifyContent: 'space-between',
    alignItems: 'center',
  },
  money: { fontVariant: ['tabular-nums'], textAlign: 'right' },
  row: {
    minHeight: 60,
    paddingHorizontal: spacing.lg,
    paddingVertical: spacing.md,
    backgroundColor: colors.surface,
    borderBottomWidth: StyleSheet.hairlineWidth,
    borderBottomColor: colors.border,
    flexDirection: 'row',
    alignItems: 'center',
    gap: spacing.md,
  },
  rowPressed: { backgroundColor: colors.subtle },
  rowText: { flex: 1, gap: 2 },
  rowRight: { alignItems: 'flex-end' },
  badge: {
    alignSelf: 'flex-start',
    borderRadius: radius.pill,
    paddingHorizontal: spacing.sm,
    paddingVertical: 2,
  },
  empty: { padding: spacing.xxl, alignItems: 'center' },
  stepper: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    paddingHorizontal: spacing.lg,
    paddingVertical: spacing.md,
  },
  stepperButton: {
    width: 44,
    height: 44,
    borderRadius: radius.pill,
    alignItems: 'center',
    justifyContent: 'center',
    backgroundColor: colors.surface,
    borderWidth: StyleSheet.hairlineWidth,
    borderColor: colors.border,
  },
});
