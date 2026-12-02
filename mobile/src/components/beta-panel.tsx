import { ActivityIndicator, Pressable, StyleSheet, Text, View } from 'react-native';

import type { Beta, Hold } from '@/types/api';
import { colors, radii, spacing } from '@/theme';

interface Props {
  beta: Beta | null;
  holds: Hold[];
  busy: boolean;
  disabled: boolean;
  onGenerate: () => void;
  onConfirm: (confirmed: boolean) => void;
}

export function BetaPanel({ beta, holds, busy, disabled, onGenerate, onConfirm }: Props) {
  if (!beta) {
    return (
      <View style={styles.card}>
        <Text style={styles.cardLabel}>Suggested beta</Text>
        <Text style={styles.muted}>
          Generate a suggested sequence for the selected color group. It is a heuristic suggestion,
          not verified movement analysis.
        </Text>
        <Pressable
          accessibilityRole="button"
          disabled={disabled || busy}
          onPress={onGenerate}
          style={({ pressed }) => [styles.button, (disabled || busy) && styles.buttonDisabled, pressed && styles.buttonPressed]}
        >
          {busy ? (
            <ActivityIndicator color="#FFFFFF" />
          ) : (
            <Text style={styles.buttonText}>Generate sequence</Text>
          )}
        </Pressable>
      </View>
    );
  }

  const holdById = new Map(holds.map((hold) => [hold.id, hold]));

  return (
    <View style={styles.card}>
      <View style={styles.headerRow}>
        <Text style={styles.cardLabel}>Suggested beta</Text>
        <Text style={styles.confidence}>
          {(beta.overall_confidence * 100).toFixed(0)}% confidence
        </Text>
      </View>

      <View style={styles.steps}>
        {beta.steps.map((step) => {
          const hold = holdById.get(step.hold_id);
          return (
            <View key={step.position} style={styles.stepRow}>
              <View style={styles.stepBadge}>
                <Text style={styles.stepBadgeText}>{step.position}</Text>
              </View>
              <Text style={styles.stepText}>
                Hold {step.position}
                {hold ? ` · ${(step.confidence * 100).toFixed(0)}%` : ''}
              </Text>
            </View>
          );
        })}
      </View>

      <View style={styles.notes}>
        {beta.notes.map((note) => (
          <Text key={note} style={styles.noteText}>
            • {note}
          </Text>
        ))}
      </View>

      <View style={styles.actions}>
        <Pressable
          accessibilityRole="button"
          disabled={busy}
          onPress={() => onConfirm(!beta.confirmed)}
          style={({ pressed }) => [styles.button, busy && styles.buttonDisabled, pressed && styles.buttonPressed]}
        >
          {busy ? (
            <ActivityIndicator color="#FFFFFF" />
          ) : (
            <Text style={styles.buttonText}>
              {beta.confirmed ? 'Unconfirm' : 'Confirm beta'}
            </Text>
          )}
        </Pressable>
        <Pressable
          accessibilityRole="button"
          disabled={busy}
          onPress={onGenerate}
          style={({ pressed }) => [styles.buttonSecondary, pressed && styles.buttonPressed]}
        >
          <Text style={styles.buttonSecondaryText}>Regenerate</Text>
        </Pressable>
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  card: {
    backgroundColor: colors.light.surface,
    borderRadius: radii.md,
    borderWidth: 1,
    borderColor: colors.light.border,
    padding: spacing.md,
    gap: spacing.sm,
  },
  headerRow: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    alignItems: 'center',
  },
  cardLabel: {
    fontSize: 12,
    fontWeight: '600',
    textTransform: 'uppercase',
    letterSpacing: 0.6,
    color: colors.light.textMuted,
  },
  confidence: {
    fontSize: 13,
    fontWeight: '600',
    color: colors.light.primary,
  },
  muted: {
    fontSize: 13,
    color: colors.light.textMuted,
    lineHeight: 18,
  },
  steps: {
    gap: spacing.xs,
  },
  stepRow: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: spacing.sm,
  },
  stepBadge: {
    width: 22,
    height: 22,
    borderRadius: 11,
    backgroundColor: colors.light.primary,
    alignItems: 'center',
    justifyContent: 'center',
  },
  stepBadgeText: {
    color: '#FFFFFF',
    fontSize: 12,
    fontWeight: '700',
  },
  stepText: {
    fontSize: 14,
    color: colors.light.text,
  },
  notes: {
    gap: 2,
  },
  noteText: {
    fontSize: 12,
    color: colors.light.textMuted,
    lineHeight: 17,
  },
  actions: {
    flexDirection: 'row',
    gap: spacing.sm,
  },
  button: {
    backgroundColor: colors.light.primary,
    borderRadius: radii.sm,
    paddingHorizontal: spacing.md,
    paddingVertical: spacing.sm,
    alignItems: 'center',
    justifyContent: 'center',
  },
  buttonDisabled: {
    opacity: 0.6,
  },
  buttonPressed: {
    opacity: 0.8,
  },
  buttonText: {
    color: '#FFFFFF',
    fontWeight: '600',
    fontSize: 14,
  },
  buttonSecondary: {
    borderRadius: radii.sm,
    borderWidth: 1,
    borderColor: colors.light.border,
    paddingHorizontal: spacing.md,
    paddingVertical: spacing.sm,
    alignItems: 'center',
    justifyContent: 'center',
    backgroundColor: colors.light.background,
  },
  buttonSecondaryText: {
    color: colors.light.text,
    fontWeight: '600',
    fontSize: 14,
  },
});
