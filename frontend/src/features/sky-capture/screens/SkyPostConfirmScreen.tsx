// src/features/sky-capture/screens/SkyPostConfirmScreen.tsx

import React from 'react';
import {
  ActivityIndicator,
  Alert,
  Image,
  Pressable,
  StyleSheet,
  Text,
  View,
} from 'react-native';
import { useSkyPostUpload } from '../hooks/useSkyPostUpload';

export interface SkyPostConfirmScreenProps {
  photoUri: string;
  latitude?: number;
  longitude?: number;
  apiBaseUrl: string;
  authToken?: string;
  onPostSuccess?: (postId: string) => void;
  onRetake?: () => void;
}

export function SkyPostConfirmScreen({
  photoUri,
  latitude,
  longitude,
  apiBaseUrl,
  authToken,
  onPostSuccess,
  onRetake,
}: SkyPostConfirmScreenProps) {
  const { submitSkyPost, isSubmitting, error, resetError } = useSkyPostUpload({
    apiBaseUrl,
    authToken,
    contentType: 'image/jpeg',
    fileExtension: 'jpg',
  });

  const handlePressPost = async () => {
    resetError();

    const created = await submitSkyPost({
      photoUri,
      latitude,
      longitude,
      capturedAt: new Date().toISOString(),
    });

    if (created) {
      Alert.alert('投稿完了', '空の写真を投稿しました。');
      onPostSuccess?.(created.id);
    }
  };

  return (
    <View style={styles.container}>
      <Image source={{ uri: photoUri }} style={styles.preview} resizeMode="cover" />

      {error ? (
        <View style={styles.errorBox}>
          <Text style={styles.errorText}>{error}</Text>
        </View>
      ) : null}

      <View style={styles.buttonRow}>
        {onRetake ? (
          <Pressable
            style={[styles.button, styles.secondaryButton]}
            onPress={onRetake}
            disabled={isSubmitting}
          >
            <Text style={styles.secondaryButtonText}>撮り直す</Text>
          </Pressable>
        ) : null}

        <Pressable
          style={[
            styles.button,
            styles.primaryButton,
            isSubmitting && styles.disabledButton,
          ]}
          onPress={handlePressPost}
          disabled={isSubmitting}
        >
          {isSubmitting ? (
            <ActivityIndicator color="#FFFFFF" />
          ) : (
            <Text style={styles.primaryButtonText}>投稿する</Text>
          )}
        </Pressable>
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  container: {
    flex: 1,
    padding: 16,
    justifyContent: 'space-between',
    backgroundColor: '#0F172A',
  },
  preview: {
    flex: 1,
    borderRadius: 16,
    marginBottom: 16,
  },
  errorBox: {
    padding: 12,
    borderRadius: 8,
    backgroundColor: '#7F1D1D',
    marginBottom: 12,
  },
  errorText: {
    color: '#FECACA',
    fontSize: 13,
  },
  buttonRow: {
    flexDirection: 'row',
    gap: 12,
  },
  button: {
    flex: 1,
    paddingVertical: 14,
    borderRadius: 12,
    alignItems: 'center',
    justifyContent: 'center',
  },
  primaryButton: {
    backgroundColor: '#2563EB',
  },
  secondaryButton: {
    backgroundColor: '#334155',
  },
  disabledButton: {
    opacity: 0.6,
  },
  primaryButtonText: {
    color: '#FFFFFF',
    fontWeight: '600',
    fontSize: 16,
  },
  secondaryButtonText: {
    color: '#E2E8F0',
    fontWeight: '600',
    fontSize: 16,
  },
});