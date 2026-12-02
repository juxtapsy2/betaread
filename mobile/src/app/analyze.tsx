import { router } from 'expo-router';
import { useState } from 'react';
import { Platform, Pressable, StyleSheet, Text, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';
import * as ImagePicker from 'expo-image-picker';

import { createAnalysis, uploadWallImage } from '@/api/analyses';
import { colors, radii, spacing } from '@/theme';

type BusyState = 'idle' | 'picking' | 'uploading';

export default function AnalyzeScreen() {
  const [busy, setBusy] = useState<BusyState>('idle');
  const [error, setError] = useState<string | null>(null);

  const startAnalysis = async (asset: ImagePicker.ImagePickerAsset) => {
    setBusy('uploading');
    setError(null);
    try {
      const upload = await uploadWallImage(asset);
      const analysis = await createAnalysis(upload.id);
      router.replace({ pathname: '/analysis/[id]', params: { id: analysis.id } });
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Upload failed');
      setBusy('idle');
    }
  };

  const pickFromLibrary = async () => {
    setBusy('picking');
    setError(null);
    try {
      if (Platform.OS !== 'web') {
        const permission = await ImagePicker.requestMediaLibraryPermissionsAsync();
        if (!permission.granted) {
          setError('Photo library permission is required to choose an image.');
          setBusy('idle');
          return;
        }
      }

      const result = await ImagePicker.launchImageLibraryAsync({
        mediaTypes: ['images'],
        quality: 1,
      });
      if (result.canceled) {
        setBusy('idle');
        return;
      }
      await startAnalysis(result.assets[0]);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Could not open the image picker');
      setBusy('idle');
    }
  };

  const takePhoto = async () => {
    setBusy('picking');
    setError(null);
    try {
      const permission = await ImagePicker.requestCameraPermissionsAsync();
      if (!permission.granted) {
        setError('Camera permission is required to take a photo.');
        setBusy('idle');
        return;
      }

      const result = await ImagePicker.launchCameraAsync({
        mediaTypes: ['images'],
        quality: 1,
      });
      if (result.canceled) {
        setBusy('idle');
        return;
      }
      await startAnalysis(result.assets[0]);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Could not open the camera');
      setBusy('idle');
    }
  };

  const disabled = busy !== 'idle';

  return (
    <SafeAreaView style={styles.safeArea}>
      <View style={styles.container}>
        <Text style={styles.title}>New analysis</Text>
        <Text style={styles.subtitle}>
          Add a photo of a bouldering wall. We will detect holds, group them by color, and suggest a
          sequence for the route you pick.
        </Text>

        <Pressable
          accessibilityRole="button"
          disabled={disabled}
          onPress={takePhoto}
          style={({ pressed }) => [styles.primaryButton, disabled && styles.disabled, pressed && styles.pressed]}
        >
          <Text style={styles.primaryButtonText}>
            {busy === 'uploading' ? 'Uploading…' : 'Take a photo'}
          </Text>
        </Pressable>

        <Pressable
          accessibilityRole="button"
          disabled={disabled}
          onPress={pickFromLibrary}
          style={({ pressed }) => [styles.secondaryButton, disabled && styles.disabled, pressed && styles.pressed]}
        >
          <Text style={styles.secondaryButtonText}>Choose from library</Text>
        </Pressable>

        {busy === 'picking' && <Text style={styles.muted}>Waiting for selection…</Text>}

        {error && (
          <View style={styles.errorBox}>
            <Text style={styles.errorText}>{error}</Text>
          </View>
        )}

        <Pressable
          accessibilityRole="button"
          disabled={disabled}
          onPress={() => router.back()}
          style={({ pressed }) => [styles.backButton, pressed && styles.pressed]}
        >
          <Text style={styles.backButtonText}>Back</Text>
        </Pressable>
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
    gap: spacing.md,
  },
  title: {
    fontSize: 24,
    fontWeight: '700',
    color: colors.light.text,
  },
  subtitle: {
    fontSize: 15,
    color: colors.light.textMuted,
    lineHeight: 21,
  },
  primaryButton: {
    backgroundColor: colors.light.primary,
    borderRadius: radii.md,
    paddingVertical: spacing.md,
    alignItems: 'center',
  },
  primaryButtonText: {
    color: '#FFFFFF',
    fontSize: 16,
    fontWeight: '700',
  },
  secondaryButton: {
    backgroundColor: colors.light.surface,
    borderWidth: 1,
    borderColor: colors.light.border,
    borderRadius: radii.md,
    paddingVertical: spacing.md,
    alignItems: 'center',
  },
  secondaryButtonText: {
    color: colors.light.text,
    fontSize: 16,
    fontWeight: '600',
  },
  disabled: {
    opacity: 0.6,
  },
  pressed: {
    opacity: 0.85,
  },
  muted: {
    fontSize: 13,
    color: colors.light.textMuted,
  },
  errorBox: {
    backgroundColor: '#FDECEC',
    borderRadius: radii.sm,
    borderWidth: 1,
    borderColor: '#F5C2C2',
    padding: spacing.sm,
  },
  errorText: {
    color: colors.light.error,
    fontSize: 14,
  },
  backButton: {
    alignSelf: 'flex-start',
    paddingVertical: spacing.sm,
  },
  backButtonText: {
    color: colors.light.primary,
    fontSize: 15,
    fontWeight: '600',
  },
});
