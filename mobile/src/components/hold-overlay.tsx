import { useState } from 'react';
import {
  Image,
  Pressable,
  StyleSheet,
  Text,
  View,
  type GestureResponderEvent,
  type LayoutChangeEvent,
} from 'react-native';

import { centeredBox, computeImageRect, normalizedTap, rgbToCss, toPixelBox } from '@/lib/overlay';
import type { Beta, ColorGroup, Hold } from '@/types/api';
import { colors, radii, spacing } from '@/theme';

const NEW_HOLD_SIZE = 0.06;

interface Props {
  imageUrl: string;
  imageWidth: number;
  imageHeight: number;
  holds: Hold[];
  colorGroups: ColorGroup[];
  beta?: Beta | null;
  selectedHoldId?: string | null;
  addMode: boolean;
  disabled?: boolean;
  onHoldPress: (holdId: string) => void;
  onAddPress: (x: number, y: number) => void;
}

export function HoldOverlay({
  imageUrl,
  imageWidth,
  imageHeight,
  holds,
  colorGroups,
  beta,
  selectedHoldId,
  addMode,
  disabled = false,
  onHoldPress,
  onAddPress,
}: Props) {
  const [container, setContainer] = useState({ width: 0, height: 0 });
  const rect = computeImageRect(container.width, container.height, imageWidth, imageHeight);

  const groupById = new Map(colorGroups.map((group) => [group.id, group]));
  const stepByHold = new Map((beta?.steps ?? []).map((step) => [step.hold_id, step.position]));

  const handleLayout = (event: LayoutChangeEvent) => {
    const { width, height } = event.nativeEvent.layout;
    setContainer({ width, height });
  };

  const handlePress = (event: GestureResponderEvent) => {
    if (disabled || !addMode) return;
    const { locationX, locationY } = event.nativeEvent;
    const point = normalizedTap(rect, locationX, locationY);
    if (!point) return;
    const box = centeredBox(point.x, point.y, NEW_HOLD_SIZE);
    onAddPress(box.x, box.y);
  };

  return (
    <View
      onLayout={handleLayout}
      style={[styles.container, addMode && styles.containerAddMode]}
      onStartShouldSetResponder={() => addMode && !disabled}
      onResponderRelease={handlePress}
    >
      {rect.width > 0 && (
        <Image
          source={{ uri: imageUrl }}
          style={{
            position: 'absolute',
            left: rect.x,
            top: rect.y,
            width: rect.width,
            height: rect.height,
          }}
          resizeMode="contain"
          accessibilityLabel="Wall image"
        />
      )}

      {rect.width > 0 &&
        holds.map((hold) => {
          const box = toPixelBox(rect, hold.bbox);
          const group = hold.color_group_id ? groupById.get(hold.color_group_id) : undefined;
          const rgb = group?.rgb ?? hold.rgb;
          const selected = hold.id === selectedHoldId;
          const step = stepByHold.get(hold.id);
          const borderColor = rgbToCss(rgb);

          return (
            <Pressable
              key={hold.id}
              disabled={disabled}
              onPress={() => onHoldPress(hold.id)}
              hitSlop={4}
              style={[
                styles.holdBox,
                {
                  left: box.left,
                  top: box.top,
                  width: Math.max(box.width, 12),
                  height: Math.max(box.height, 12),
                  borderColor,
                },
                selected && styles.holdBoxSelected,
              ]}
              accessibilityRole="button"
              accessibilityLabel={`Hold${hold.source === 'user' ? ' (added by you)' : ''}`}
            >
              {step !== undefined && (
                <View style={[styles.badge, { backgroundColor: borderColor }]}>
                  <Text style={styles.badgeText}>{step}</Text>
                </View>
              )}
            </Pressable>
          );
        })}

      {addMode && (
        <View pointerEvents="none" style={styles.addHint}>
          <Text style={styles.addHintText}>Tap the image to add a hold</Text>
        </View>
      )}
    </View>
  );
}

const styles = StyleSheet.create({
  container: {
    width: '100%',
    aspectRatio: 3 / 4,
    backgroundColor: colors.light.surface,
    borderRadius: radii.md,
    borderWidth: 1,
    borderColor: colors.light.border,
    overflow: 'hidden',
  },
  containerAddMode: {
    borderColor: colors.light.primary,
    borderWidth: 2,
  },
  holdBox: {
    position: 'absolute',
    borderWidth: 2,
    borderRadius: 4,
    backgroundColor: 'transparent',
  },
  holdBoxSelected: {
    borderWidth: 3,
    borderStyle: 'dashed',
  },
  badge: {
    position: 'absolute',
    top: -10,
    left: -10,
    minWidth: 20,
    height: 20,
    borderRadius: 10,
    alignItems: 'center',
    justifyContent: 'center',
    paddingHorizontal: 4,
  },
  badgeText: {
    color: '#FFFFFF',
    fontSize: 11,
    fontWeight: '700',
  },
  addHint: {
    position: 'absolute',
    bottom: spacing.sm,
    alignSelf: 'center',
    backgroundColor: 'rgba(18, 20, 26, 0.75)',
    borderRadius: radii.sm,
    paddingHorizontal: spacing.sm,
    paddingVertical: spacing.xs,
  },
  addHintText: {
    color: '#FFFFFF',
    fontSize: 12,
  },
});
