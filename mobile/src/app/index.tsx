import { router } from 'expo-router';
import { ActivityIndicator, Pressable, ScrollView, StyleSheet, Text, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { useAnalyses } from '@/hooks/use-analyses';
import { useHealth } from '@/hooks/use-health';
import { colors, radii, spacing } from '@/theme';
import type { AnalysisStatus } from '@/types/api';

const STATUS_COLOR: Record<AnalysisStatus, string> = {
  pending: '#B7791F',
  processing: '#208AEF',
  completed: '#1F9D55',
  failed: '#D64545',
};

export default function HomeScreen() {
  const health = useHealth();
  const analyses = useAnalyses();

  return (
    <SafeAreaView style={styles.safeArea}>
      <ScrollView contentContainerStyle={styles.container}>
        <Text style={styles.title}>Bouldering Beta Assistant</Text>
        <Text style={styles.subtitle}>Detect holds, read beta, climb smarter.</Text>

        <Pressable
          accessibilityRole="button"
          onPress={() => router.push('/analyze')}
          style={({ pressed }) => [styles.ctaButton, pressed && styles.pressed]}
        >
          <Text style={styles.ctaButtonText}>Analyze a wall photo</Text>
        </Pressable>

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
            style={({ pressed }) => [styles.button, pressed && styles.pressed]}
          >
            <Text style={styles.buttonText}>Retry</Text>
          </Pressable>
        </View>

        <View style={styles.card}>
          <View style={styles.rowBetween}>
            <Text style={styles.cardLabel}>Recent analyses</Text>
            {analyses.status === 'ready' && (
              <Pressable accessibilityRole="button" onPress={analyses.reload} hitSlop={8}>
                <Text style={styles.linkText}>Refresh</Text>
              </Pressable>
            )}
          </View>

          {analyses.status === 'loading' && (
            <View style={styles.row}>
              <ActivityIndicator color={colors.light.primary} />
              <Text style={styles.muted}>Loading…</Text>
            </View>
          )}

          {analyses.status === 'error' && (
            <View>
              <Text style={styles.muted}>{analyses.message}</Text>
              <Pressable accessibilityRole="button" onPress={analyses.reload}>
                <Text style={styles.linkText}>Retry</Text>
              </Pressable>
            </View>
          )}

          {analyses.status === 'ready' && analyses.items.length === 0 && (
            <Text style={styles.muted}>
              No analyses yet. Add a wall photo to detect holds and suggest beta.
            </Text>
          )}

          {analyses.status === 'ready' &&
            analyses.items.map((item) => (
              <Pressable
                key={item.id}
                accessibilityRole="button"
                onPress={() => router.push({ pathname: '/analysis/[id]', params: { id: item.id } })}
                style={({ pressed }) => [styles.analysisRow, pressed && styles.pressed]}
              >
                <View
                  style={[styles.statusDot, { backgroundColor: STATUS_COLOR[item.status] }]}
                />
                <View style={styles.analysisInfo}>
                  <Text style={styles.analysisTitle} numberOfLines={1}>
                    {item.status === 'failed' ? (item.error ?? 'Failed analysis') : 'Wall analysis'}
                  </Text>
                  <Text style={styles.analysisMeta}>
                    {new Date(item.created_at).toLocaleString()}
                  </Text>
                </View>
                <Text style={styles.chevron}>›</Text>
              </Pressable>
            ))}
        </View>
      </ScrollView>
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  safeArea: {
    flex: 1,
    backgroundColor: colors.light.background,
  },
  container: {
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
    marginBottom: spacing.xs,
  },
  ctaButton: {
    backgroundColor: colors.light.primary,
    borderRadius: radii.md,
    paddingVertical: spacing.md,
    alignItems: 'center',
    marginBottom: spacing.sm,
  },
  ctaButtonText: {
    color: '#FFFFFF',
    fontSize: 16,
    fontWeight: '700',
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
  rowBetween: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    alignItems: 'center',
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
  buttonText: {
    color: '#FFFFFF',
    fontWeight: '600',
  },
  linkText: {
    color: colors.light.primary,
    fontSize: 13,
    fontWeight: '600',
  },
  analysisRow: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: spacing.sm,
    paddingVertical: spacing.sm,
    borderTopWidth: 1,
    borderTopColor: colors.light.border,
  },
  statusDot: {
    width: 10,
    height: 10,
    borderRadius: 5,
  },
  analysisInfo: {
    flex: 1,
    gap: 2,
  },
  analysisTitle: {
    fontSize: 14,
    fontWeight: '600',
    color: colors.light.text,
  },
  analysisMeta: {
    fontSize: 12,
    color: colors.light.textMuted,
  },
  chevron: {
    fontSize: 22,
    color: colors.light.textMuted,
  },
  pressed: {
    opacity: 0.8,
  },
});
