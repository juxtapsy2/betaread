import { ActivityIndicator, Pressable, StyleSheet, Text, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { useHealth } from '@/hooks/use-health';
import { colors, radii, spacing } from '@/theme';

export default function HomeScreen() {
  const health = useHealth();

  return (
    <SafeAreaView style={styles.safeArea}>
      <View style={styles.container}>
        <Text style={styles.title}>Bouldering Beta Assistant</Text>
        <Text style={styles.subtitle}>Detect holds, read beta, climb smarter.</Text>

        <View style={styles.card}>
          <Text style={styles.cardLabel}>Backend</Text>

          {health.status === 'loading' && (
            <View style={styles.row}>
              <ActivityIndicator color={colors.light.primary} />
              <Text style={styles.muted}>Checking connection…</Text>
            </View>
          )}

          {health.status === 'success' && (
            <View>
              <Text style={[styles.status, { color: colors.light.success }]}>
                {health.data.status}
                {health.data.version ? ` · v${health.data.version}` : ''}
              </Text>
              <Text style={styles.muted}>API is reachable.</Text>
            </View>
          )}

          {health.status === 'error' && (
            <View>
              <Text style={[styles.status, { color: colors.light.error }]}>unavailable</Text>
              <Text style={styles.muted}>{health.message}</Text>
            </View>
          )}

          <Pressable
            accessibilityRole="button"
            onPress={health.reload}
            style={({ pressed }) => [styles.button, pressed && styles.buttonPressed]}
          >
            <Text style={styles.buttonText}>Retry</Text>
          </Pressable>
        </View>
      </View>
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  safeArea: {
    flex: 1,
    backgroundColor: colors.light.background,
  },
  container: {
    flex: 1,
    padding: spacing.lg,
    gap: spacing.sm,
  },
  title: {
    fontSize: 24,
    fontWeight: '700',
    color: colors.light.text,
  },
  subtitle: {
    fontSize: 15,
    color: colors.light.textMuted,
    marginBottom: spacing.md,
  },
  card: {
    backgroundColor: colors.light.surface,
    borderRadius: radii.md,
    borderWidth: 1,
    borderColor: colors.light.border,
    padding: spacing.md,
    gap: spacing.sm,
  },
  cardLabel: {
    fontSize: 12,
    fontWeight: '600',
    textTransform: 'uppercase',
    letterSpacing: 0.6,
    color: colors.light.textMuted,
  },
  row: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: spacing.sm,
  },
  status: {
    fontSize: 18,
    fontWeight: '600',
  },
  muted: {
    fontSize: 14,
    color: colors.light.textMuted,
  },
  button: {
    alignSelf: 'flex-start',
    backgroundColor: colors.light.primary,
    borderRadius: radii.sm,
    paddingHorizontal: spacing.md,
    paddingVertical: spacing.sm,
    marginTop: spacing.xs,
  },
  buttonPressed: {
    opacity: 0.8,
  },
  buttonText: {
    color: '#FFFFFF',
    fontWeight: '600',
  },
});
