// frontend/src/features/sky-capture/screens/SkyCaptureFlowScreen.tsx

import Geolocation from '@react-native-community/geolocation';
import React, {
  type ComponentRef,
  useCallback,
  useEffect,
  useRef,
  useState,
} from 'react';
import {
  ActivityIndicator,
  Platform,
  Pressable,
  StyleSheet,
  Text,
  View,
} from 'react-native';
import {
  Camera,
  useCameraDevice,
  useCameraPermission,
} from 'react-native-vision-camera';
import { SkyPostConfirmScreen } from './SkyPostConfirmScreen';

interface SkyCaptureFlowScreenProps {
  apiBaseUrl: string;
  authToken?: string;
  onPostCompleted?: (postId: string) => void;
}

type CapturedCoords = {
  latitude: number;
  longitude: number;
};

function toFileUri(path: string): string {
  if (path.startsWith('file://') || path.startsWith('content://')) {
    return path;
  }
  return Platform.OS === 'android' ? `file://${path}` : `file://${path}`;
}

function getCurrentCoords(): Promise<CapturedCoords | undefined> {
  return new Promise((resolve) => {
    Geolocation.getCurrentPosition(
      (position) => {
        resolve({
          latitude: position.coords.latitude,
          longitude: position.coords.longitude,
        });
      },
      () => {
        // 位置情報が取得できない場合でも撮影・投稿フロー自体は止めない
        resolve(undefined);
      },
      {
        enableHighAccuracy: false,
        timeout: 4000,
        maximumAge: 30000,
      }
    );
  });
}

export function SkyCaptureFlowScreen({
  apiBaseUrl,
  authToken,
  onPostCompleted,
}: SkyCaptureFlowScreenProps) {
  const cameraRef = useRef<ComponentRef<typeof Camera>>(null);
  const device = useCameraDevice('back');
  const { hasPermission, requestPermission } = useCameraPermission();

  const [capturedPhotoUri, setCapturedPhotoUri] = useState<string | null>(null);
  const [capturedCoords, setCapturedCoords] = useState<CapturedCoords | undefined>(
    undefined
  );
  const [isTakingPhoto, setIsTakingPhoto] = useState(false);
  const [captureError, setCaptureError] = useState<string | null>(null);

  useEffect(() => {
    if (!hasPermission) {
      void requestPermission();
    }
  }, [hasPermission, requestPermission]);

  const handleTakePhoto = useCallback(async () => {
    if (!cameraRef.current || isTakingPhoto) {
      return;
    }

    setIsTakingPhoto(true);
    setCaptureError(null);

    try {
      const camera = cameraRef.current as unknown as {
        takePhoto?: (options?: {
          flash?: 'off' | 'on' | 'auto';
        }) => Promise<{ path?: string }>;
      };
      const [photo, coords] = await Promise.all([
        camera.takePhoto?.({ flash: 'off' }),
        getCurrentCoords(),
      ]);

      if (!photo?.path) {
        throw new Error('撮影された画像のパスを取得できませんでした。');
      }

      setCapturedCoords(coords);
      setCapturedPhotoUri(toFileUri(photo.path));
    } catch (err) {
      const message =
        err instanceof Error ? err.message : '写真の撮影に失敗しました。';
      setCaptureError(message);
    } finally {
      setIsTakingPhoto(false);
    }
  }, [isTakingPhoto]);

  const handleRetake = useCallback(() => {
    setCapturedPhotoUri(null);
    setCapturedCoords(undefined);
    setCaptureError(null);
  }, []);

  if (capturedPhotoUri) {
    return (
      <SkyPostConfirmScreen
        photoUri={capturedPhotoUri}
        latitude={capturedCoords?.latitude}
        longitude={capturedCoords?.longitude}
        apiBaseUrl={apiBaseUrl}
        authToken={authToken}
        onRetake={handleRetake}
        onPostSuccess={(postId) => {
          setCapturedPhotoUri(null);
          setCapturedCoords(undefined);
          onPostCompleted?.(postId);
        }}
      />
    );
  }

  if (!hasPermission) {
    return (
      <View style={styles.centerContainer}>
        <Text style={styles.infoText}>カメラの利用許可が必要です。</Text>
        <Pressable
          style={styles.permissionButton}
          onPress={() => void requestPermission()}
        >
          <Text style={styles.buttonText}>権限を許可する</Text>
        </Pressable>
      </View>
    );
  }

  if (!device) {
    return (
      <View style={styles.centerContainer}>
        <Text style={styles.infoText}>カメラデバイスを検出できませんでした。</Text>
      </View>
    );
  }

  return (
    <View style={styles.container}>
      <Camera
        ref={cameraRef}
        style={StyleSheet.absoluteFill}
        device={device}
        isActive={!capturedPhotoUri}
      />

      {captureError ? (
        <View style={styles.errorBanner}>
          <Text style={styles.errorText}>{captureError}</Text>
        </View>
      ) : null}

      <View style={styles.shutterArea}>
        <Pressable
          style={[styles.shutterButton, isTakingPhoto && styles.disabledButton]}
          onPress={() => void handleTakePhoto()}
          disabled={isTakingPhoto}
        >
          {isTakingPhoto ? (
            <ActivityIndicator color="#0F172A" />
          ) : (
            <View style={styles.shutterInner} />
          )}
        </Pressable>
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  container: {
    flex: 1,
    backgroundColor: '#000000',
  },
  centerContainer: {
    flex: 1,
    backgroundColor: '#0F172A',
    alignItems: 'center',
    justifyContent: 'center',
    padding: 24,
    gap: 16,
  },
  infoText: {
    color: '#F8FAFC',
    fontSize: 15,
    textAlign: 'center',
  },
  permissionButton: {
    backgroundColor: '#2563EB',
    paddingHorizontal: 20,
    paddingVertical: 12,
    borderRadius: 10,
  },
  errorBanner: {
    position: 'absolute',
    top: 56,
    left: 16,
    right: 16,
    backgroundColor: 'rgba(127, 29, 29, 0.92)',
    padding: 12,
    borderRadius: 8,
  },
  errorText: {
    color: '#FECACA',
    fontSize: 13,
  },
  shutterArea: {
    position: 'absolute',
    bottom: 40,
    left: 0,
    right: 0,
    alignItems: 'center',
  },
  shutterButton: {
    width: 76,
    height: 76,
    borderRadius: 38,
    backgroundColor: '#FFFFFF',
    alignItems: 'center',
    justifyContent: 'center',
    borderWidth: 4,
    borderColor: 'rgba(255, 255, 255, 0.45)',
  },
  shutterInner: {
    width: 60,
    height: 60,
    borderRadius: 30,
    backgroundColor: '#FFFFFF',
  },
  disabledButton: {
    opacity: 0.6,
  },
  buttonText: {
    color: '#FFFFFF',
    fontWeight: '600',
    fontSize: 15,
  },
});