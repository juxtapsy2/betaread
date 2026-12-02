import { router, useLocalSearchParams } from 'expo-router';
import { useMemo, useState } from 'react';
import {
  ActivityIndicator,
  Pressable,
  ScrollView,
  StyleSheet,
  Text,
  View,
} from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { BetaPanel } from '@/components/beta-panel';
import { ColorGroupChips } from '@/components/color-group-chips';
import { HoldOverlay } from '@/components/hold-overlay';
import { getApiBaseUrl } from '@/api/client';
import { useAnalysis } from '@/hooks/use-analysis';
import { colors, radii, spacing } from '@/theme';

const STATUS_LABEL: Record<string, string> = {
  pending: 'Queued',
  processing: 'Analyzing…',
  completed: 'Completed',
  failed: 'Failed',
};

export default function AnalysisScreen() {
  const { id } = useLocalSearchParams<{ id: string }>();
  const analysis = useAnalysis(id);

  const [selection, setSelection] = useState<{
    analysisId: string;
    groupId: string;
  } | null>(null);
  const [selectedHoldId, setSelectedHoldId] = useState<string | null>(null);
  const [addMode, setAddMode] = useState(false);
  const [busy, setBusy] = useState(false);

  const detail = analysis.status === 'ready' ? analysis.detail : null;

  // User selection wins while it belongs to this analysis; otherwise default
  // the route selection to the largest color group.
  const defaultGroupId = useMemo(() => {
    if (!detail || detail.color_groups.length === 0) return null;
    return [...detail.color_groups].sort((a, b) => b.hold_count - a.hold_count)[0].id;
  }, [detail]);
  const selectedGroupId =
    selection && detail && selection.analysisId === detail.id
      ? selection.groupId
      : defaultGroupId;

  const selectedHold = useMemo(
    () => detail?.holds.find((hold) => hold.id === selectedHoldId) ?? null,
    [detail, selectedHoldId],
  );

  const runBusy = async (action: () => Promise<void>) => {
    setBusy(true);
    try {
      await action();
    } finally {
      setBusy(false);
    }
  };

  if (analysis.status === 'loading') {
    return (
      <SafeAreaView style={styles.safeArea}>
        <View style={styles.centered}>
          <ActivityIndicator size="large" color={colors.light.primary} />
          <Text style={styles.muted}>Loading analysis…</Text>
        </View>
      </SafeAreaView>
    );
  }

  if (analysis.status === 'error') {
    return (
      <SafeAreaView style={styles.safeArea}>
        <View style={styles.centered}>
          <Text style={styles.errorTitle}>Could not load analysis</Text>
          <Text style={styles.muted}>{analysis.message}</Text>
          <Pressable
            accessibilityRole="button"
            onPress={analysis.reload}
            style={({ pressed }) => [styles.primaryButton, pressed && styles.pressed]}
          >
            <Text style={styles.primaryButtonText}>Retry</Text>
          </Pressable>
          <Pressable accessibilityRole="button" onPress={() => router.back()}>
            <Text style={styles.linkText}>Back</Text>
          </Pressable>
        </View>
      </SafeAreaView>
    );
  }

  if (!detail) return null;

  const completed = detail.status === 'completed';
  const processing = detail.status === 'pending' || detail.status === 'processing';
  const failed = detail.status === 'failed';
  const imageUrl = `${getApiBaseUrl()}${detail.image_url}`;
  const hasSize = Boolean(detail.width && detail.height);

  const handleHoldPress = (holdId: string) => {
    if (addMode) return;
    setSelectedHoldId((current) => (current === holdId ? null : holdId));
  };

  const handleChipSelect = (groupId: string) => {
    if (selectedHold) {
      const holdId = selectedHold.id;
      setSelectedHoldId(null);
      void runBusy(() => analysis.moveHold(holdId, groupId));
      return;
    }
    setSelection({ analysisId: detail.id, groupId });
  };

  const handleAddPress = (x: number, y: number) => {
    if (!selectedGroupId) return;
    setAddMode(false);
    void runBusy(() =>
      analysis.addHold({ x, y, w: 0.06, h: 0.06, colorGroupId: selectedGroupId }),
    );
  };

  return (
    <SafeAreaView style={styles.safeArea}>
      <ScrollView contentContainerStyle={styles.container}>
        <View style={styles.headerRow}>
          <Pressable accessibilityRole="button" onPress={() => router.back()} hitSlop={8}>
            <Text style={styles.linkText}>‹ Back</Text>
          </Pressable>
          <Text style={[styles.statusPill, failed && styles.statusPillFailed]}>
            {STATUS_LABEL[detail.status] ?? detail.status}
          </Text>
        </View>

        <Text style={styles.title}>Route analysis</Text>

        {failed && (
          <View style={styles.errorBox}>
            <Text style={styles.errorText}>
              {detail.error ?? 'Analysis failed. Try uploading another photo.'}
            </Text>
            <Pressable accessibilityRole="button" onPress={analysis.reload}>
              <Text style={styles.linkText}>Retry</Text>
            </Pressable>
          </View>
        )}

        {processing && (
          <View style={styles.banner}>
            <ActivityIndicator color={colors.light.primary} />
            <Text style={styles.bannerText}>
              Detecting holds and colors… this usually takes a few seconds.
            </Text>
          </View>
        )}

        {hasSize && (
          <HoldOverlay
            imageUrl={imageUrl}
            imageWidth={detail.width ?? 1}
            imageHeight={detail.height ?? 1}
            holds={detail.holds}
            colorGroups={detail.color_groups}
            beta={detail.beta}
            selectedHoldId={selectedHoldId}
            addMode={addMode}
            disabled={!completed || busy}
            onHoldPress={handleHoldPress}
            onAddPress={handleAddPress}
          />
        )}

        {completed && (
          <View style={styles.toolbar}>
            <ColorGroupChips
              groups={detail.color_groups}
              selectedGroupId={selectedGroupId}
              mode={selectedHold ? 'move' : 'select'}
              onSelect={handleChipSelect}
              disabled={busy}
            />
            <View style={styles.toolbarButtons}>
              <Pressable
                accessibilityRole="button"
                disabled={!selectedGroupId || busy}
                onPress={() => setAddMode((value) => !value)}
                style={({ pressed }) => [
                  styles.smallButton,
                  addMode && styles.smallButtonActive,
                  (!selectedGroupId || busy) && styles.disabled,
                  pressed && styles.pressed,
                ]}
              >
                <Text style={[styles.smallButtonText, addMode && styles.smallButtonTextActive]}>
                  {addMode ? 'Cancel add' : 'Add hold'}
                </Text>
              </Pressable>
              {selectedHold && (
                <>
                  <View style={styles.selectionInfo}>
                    <Text style={styles.selectionText} numberOfLines={2}>
                      Selected hold — tap a color group to move it
                    </Text>
                  </View>
                  <Pressable
                    accessibilityRole="button"
                    disabled={busy}
                    onPress={() => {
                      const holdId = selectedHold.id;
                      setSelectedHoldId(null);
                      void runBusy(() => analysis.deleteHold(holdId));
                    }}
                    style={({ pressed }) => [styles.dangerButton, pressed && styles.pressed]}
                  >
                    <Text style={styles.dangerButtonText}>Delete</Text>
                  </Pressable>
                  <Pressable
                    accessibilityRole="button"
                    onPress={() => setSelectedHoldId(null)}
                    style={({ pressed }) => [styles.smallButton, pressed && styles.pressed]}
                  >
                    <Text style={styles.smallButtonText}>Cancel</Text>
                  </Pressable>
                </>
              )}
            </View>
          </View>
        )}

        {analysis.actionError && (
          <View style={styles.errorBox}>
            <Text style={styles.errorText}>{analysis.actionError}</Text>
          </View>
        )}

        {completed && (
          <BetaPanel
            beta={detail.beta ?? null}
            holds={detail.holds}
            busy={busy}
            disabled={!selectedGroupId}
            onGenerate={() => {
              if (selectedGroupId) void runBusy(() => analysis.generateBeta(selectedGroupId));
            }}
            onConfirm={(confirmed) => void runBusy(() => analysis.confirmBeta(confirmed))}
          />
        )}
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
    gap: spacing.md,
  },
  centered: {
    flex: 1,
    alignItems: 'center',
    justifyContent: 'center',
    gap: spacing.md,
    padding: spacing.lg,
  },
  headerRow: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    alignItems: 'center',
  },
  statusPill: {
    fontSize: 12,
    fontWeight: '700',
    color: colors.light.primary,
    backgroundColor: '#E8F3FE',
    borderRadius: 999,
    paddingHorizontal: spacing.sm,
    paddingVertical: spacing.xs,
    overflow: 'hidden',
  },
  statusPillFailed: {
    color: colors.light.error,
    backgroundColor: '#FDECEC',
  },
  title: {
    fontSize: 22,
    fontWeight: '700',
    color: colors.light.text,
  },
  banner: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: spacing.sm,
    backgroundColor: '#E8F3FE',
    borderRadius: radii.sm,
    padding: spacing.sm,
  },
  bannerText: {
    flex: 1,
    fontSize: 13,
    color: colors.light.text,
  },
  toolbar: {
    gap: spacing.sm,
  },
  toolbarButtons: {
    flexDirection: 'row',
    flexWrap: 'wrap',
    alignItems: 'center',
    gap: spacing.sm,
  },
  smallButton: {
    borderWidth: 1,
    borderColor: colors.light.border,
    backgroundColor: colors.light.surface,
    borderRadius: radii.sm,
    paddingHorizontal: spacing.sm,
    paddingVertical: spacing.xs + 2,
  },
  smallButtonActive: {
    borderColor: colors.light.primary,
    backgroundColor: '#E8F3FE',
  },
  smallButtonText: {
    fontSize: 13,
    fontWeight: '600',
    color: colors.light.text,
  },
  smallButtonTextActive: {
    color: colors.light.primary,
  },
  selectionInfo: {
    flex: 1,
    minWidth: 140,
  },
  selectionText: {
    fontSize: 12,
    color: colors.light.textMuted,
  },
  dangerButton: {
    backgroundColor: colors.light.error,
    borderRadius: radii.sm,
    paddingHorizontal: spacing.sm,
    paddingVertical: spacing.xs + 2,
  },
  dangerButtonText: {
    color: '#FFFFFF',
    fontSize: 13,
    fontWeight: '700',
  },
  primaryButton: {
    backgroundColor: colors.light.primary,
    borderRadius: radii.sm,
    paddingHorizontal: spacing.lg,
    paddingVertical: spacing.sm,
  },
  primaryButtonText: {
    color: '#FFFFFF',
    fontWeight: '700',
  },
  linkText: {
    color: colors.light.primary,
    fontSize: 15,
    fontWeight: '600',
  },
  muted: {
    fontSize: 14,
    color: colors.light.textMuted,
    textAlign: 'center',
  },
  errorTitle: {
    fontSize: 17,
    fontWeight: '700',
    color: colors.light.text,
  },
  errorBox: {
    backgroundColor: '#FDECEC',
    borderRadius: radii.sm,
    borderWidth: 1,
    borderColor: '#F5C2C2',
    padding: spacing.sm,
    gap: spacing.xs,
  },
  errorText: {
    color: colors.light.error,
    fontSize: 14,
  },
  disabled: {
    opacity: 0.5,
  },
  pressed: {
    opacity: 0.8,
  },
});
