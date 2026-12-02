import { Pressable, ScrollView, StyleSheet, Text, View } from 'react-native';

import { rgbToCss } from '@/lib/overlay';
import type { ColorGroup } from '@/types/api';
import { colors, spacing } from '@/theme';

interface Props {
  groups: ColorGroup[];
  selectedGroupId: string | null;
  mode: 'select' | 'move';
  onSelect: (groupId: string) => void;
  disabled?: boolean;
}

export function ColorGroupChips({ groups, selectedGroupId, mode, onSelect, disabled }: Props) {
  if (groups.length === 0) {
    return <Text style={styles.empty}>No color groups detected.</Text>;
  }

  return (
    <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={styles.row}>
      {groups.map((group) => {
        const selected = group.id === selectedGroupId;
        return (
          <Pressable
            key={group.id}
            disabled={disabled}
            onPress={() => onSelect(group.id)}
            style={[styles.chip, selected && styles.chipSelected]}
            accessibilityRole="button"
            accessibilityState={{ selected }}
            accessibilityLabel={`Color group ${group.label}, ${group.hold_count} holds`}
          >
            <View style={[styles.swatch, { backgroundColor: rgbToCss(group.rgb) }]} />
            <Text style={[styles.label, selected && styles.labelSelected]}>
              {group.label} · {group.hold_count}
            </Text>
          </Pressable>
        );
      })}
      {mode === 'move' && <Text style={styles.hint}>Tap a group to move the selected hold</Text>}
    </ScrollView>
  );
}

const styles = StyleSheet.create({
  row: {
    gap: spacing.sm,
    alignItems: 'center',
    paddingVertical: spacing.xs,
  },
  chip: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: spacing.xs,
    borderWidth: 1,
    borderColor: colors.light.border,
    backgroundColor: colors.light.surface,
    borderRadius: 999,
    paddingHorizontal: spacing.sm,
    paddingVertical: spacing.xs + 2,
  },
  chipSelected: {
    borderColor: colors.light.primary,
    borderWidth: 2,
  },
  swatch: {
    width: 14,
    height: 14,
    borderRadius: 7,
    borderWidth: 1,
    borderColor: 'rgba(0,0,0,0.2)',
  },
  label: {
    fontSize: 13,
    color: colors.light.text,
    textTransform: 'capitalize',
  },
  labelSelected: {
    fontWeight: '700',
  },
  hint: {
    fontSize: 12,
    color: colors.light.textMuted,
    marginLeft: spacing.xs,
  },
  empty: {
    fontSize: 13,
    color: colors.light.textMuted,
  },
});
