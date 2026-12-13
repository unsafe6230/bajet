import { useState } from 'react';
import { Alert, Linking, ScrollView, StyleSheet, View } from 'react-native';
import Constants from 'expo-constants';
import { useRouter } from 'expo-router';
import { ApiClient } from '../../src/api/client';
import { useAuth } from '../../src/lib/auth';
import { id } from '../../src/i18n/id';
import { ActionButton, AppText, Card, Screen } from '../../src/ui/primitives';
import { SectionHeader } from '../../src/ui/lists';
import { colors, spacing } from '../../src/ui/theme';

function lastUsed(value: string): string {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return '—';
  return date.toLocaleString('id-ID', { dateStyle: 'medium', timeStyle: 'short' });
}

export default function SettingsScreen() {
  const router = useRouter();
  const { session, signOut } = useAuth();
  const [busy, setBusy] = useState(false);

  if (!session) {
    return <Screen />;
  }

  const disconnect = async () => {
    setBusy(true);
    try {
      if (session.deviceId) {
        const client = new ApiClient(session.server, session.token);
        await client.delete(`/api/v1/devices/${session.deviceId}`).catch(() => undefined);
      }
      await signOut();
      router.replace('/pair');
    } catch (cause) {
      Alert.alert('Gagal', (cause as Error).message);
    } finally {
      setBusy(false);
    }
  };

  return (
    <Screen>
      <ScrollView contentContainerStyle={styles.content}>
        <View style={styles.top}>
          <AppText size="hero" weight="700">{id.settings.title}</AppText>
          <AppText tone="muted">{`${id.settings.connectedAs} ${session.user.display_name}`}</AppText>
        </View>

        <SectionHeader title={id.settings.server} />
        <Card style={styles.card}>
          <InfoRow label={id.settings.server} value={session.server} />
          <InfoRow label={id.settings.budget} value={session.budget.name} />
          <InfoRow label={id.settings.scopes} value={session.scopes.join(', ')} />
        </Card>

        <SectionHeader title={id.settings.device} />
        <Card style={styles.card}>
          <InfoRow label={id.settings.deviceName} value={session.deviceName} />
          <InfoRow label={id.settings.platform} value={session.platform} />
          <InfoRow label={id.settings.lastUsed} value={lastUsed(session.lastUsedAt)} />
          <InfoRow label={id.settings.version} value={Constants.expoConfig?.version ?? '0.1.0'} />
          <AppText size="small" tone="muted">{id.settings.disconnectNote}</AppText>
          <ActionButton
            title={busy ? id.common.loading : id.settings.disconnect}
            variant="danger"
            onPress={() => void disconnect()}
            loading={busy}
          />
        </Card>

        <SectionHeader title="Web" />
        <Card style={styles.card}>
          <ActionButton
            title={id.settings.openWeb}
            variant="ghost"
            onPress={() => void Linking.openURL(session.server)}
          />
        </Card>
      </ScrollView>
    </Screen>
  );
}

function InfoRow({ label, value }: { label: string; value: string }) {
  return (
    <View style={styles.infoRow}>
      <AppText size="small" tone="muted">{label}</AppText>
      <AppText size="small" weight="600" style={styles.infoValue}>{value}</AppText>
    </View>
  );
}

const styles = StyleSheet.create({
  content: { paddingBottom: spacing.xxl },
  top: { paddingHorizontal: spacing.lg, paddingTop: spacing.lg, gap: spacing.xs },
  card: { marginHorizontal: spacing.lg, gap: spacing.md },
  infoRow: { flexDirection: 'row', justifyContent: 'space-between', gap: spacing.md },
  infoValue: { flex: 1, textAlign: 'right', color: colors.text },
});
