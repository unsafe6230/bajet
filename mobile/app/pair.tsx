import { useState } from 'react';
import {
  KeyboardAvoidingView,
  Platform,
  ScrollView,
  StyleSheet,
  View,
} from 'react-native';
import * as Device from 'expo-device';
import { useRouter } from 'expo-router';
import { claimPairing, normalizeCode, PairingError } from '../src/api/pairing';
import { SecureStoreUnavailableError, type Session } from '../src/lib/session';
import { useAuth } from '../src/lib/auth';
import { id } from '../src/i18n/id';
import { ActionButton, AppText, Card, ErrorBanner, Field, Screen } from '../src/ui/primitives';
import { colors, spacing } from '../src/ui/theme';

function defaultServer(): string {
  return Platform.OS === 'android' ? 'http://10.0.2.2:8080' : 'http://localhost:8080';
}

function deviceName(): string {
  const model = Device.modelName ?? Platform.OS;
  return `${model} (${Platform.OS})`.slice(0, 80);
}

export default function PairScreen() {
  const router = useRouter();
  const { signIn } = useAuth();
  const [server, setServer] = useState(defaultServer());
  const [code, setCode] = useState('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const connect = async () => {
    setBusy(true);
    setError(null);
    try {
      const result = await claimPairing(server, code, deviceName());
      const next: Session = {
        server: result.server,
        token: result.claimed.token,
        deviceId: result.claimed.device?.public_id,
        deviceName: result.claimed.device?.name ?? result.deviceName,
        platform: result.claimed.device?.platform ?? Platform.OS,
        lastUsedAt: new Date().toISOString(),
        scopes: result.claimed.scopes,
        user: result.claimed.user,
        budget: result.claimed.budget,
      };
      await signIn(next);
      router.replace('/(tabs)/budget');
    } catch (cause) {
      if (cause instanceof SecureStoreUnavailableError) {
        setError(id.pair.secureMissing);
      } else if (cause instanceof PairingError) {
        setError(cause.message);
      } else {
        setError((cause as Error).message);
      }
    } finally {
      setBusy(false);
    }
  };

  return (
    <Screen>
      <KeyboardAvoidingView
        style={styles.flex}
        behavior={Platform.OS === 'ios' ? 'padding' : undefined}
      >
        <ScrollView contentContainerStyle={styles.content} keyboardShouldPersistTaps="handled">
          <View style={styles.hero}>
            <AppText size="hero" weight="700" tone="brand">{id.app}</AppText>
            <AppText size="title" weight="700">{id.pair.title}</AppText>
            <AppText tone="muted">
              Masukkan alamat server dan kode 6 angka dari web.
            </AppText>
          </View>

          <Card style={styles.card}>
            <Field
              label={id.pair.server}
              value={server}
              onChangeText={setServer}
              autoCapitalize="none"
              autoCorrect={false}
              keyboardType="url"
              hint={id.pair.serverHint}
            />
            <Field
              label={id.pair.code}
              value={code}
              onChangeText={(value) => setCode(normalizeCode(value))}
              keyboardType="number-pad"
              maxLength={6}
              placeholder="000000"
              hint={id.pair.codeHint}
              style={styles.codeInput}
            />
            <ErrorBanner message={error} />
            <ActionButton
              title={busy ? id.pair.connecting : id.pair.connect}
              onPress={() => void connect()}
              loading={busy}
              disabled={code.length !== 6}
            />
          </Card>
        </ScrollView>
      </KeyboardAvoidingView>
    </Screen>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  content: { padding: spacing.lg, gap: spacing.lg, paddingTop: spacing.xxl },
  hero: { gap: spacing.xs, paddingTop: spacing.xl },
  card: { gap: spacing.lg },
  codeInput: { fontSize: 28, letterSpacing: 8, textAlign: 'center' },
});
