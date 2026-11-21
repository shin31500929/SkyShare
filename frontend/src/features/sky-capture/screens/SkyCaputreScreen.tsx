import React, { useEffect } from 'react';
import {
  ActivityIndicator,
  Button,
  Image,
  StyleSheet,
  Text,
  View,
} from 'react-native';
import {
  Camera,
  useCameraDevice,
  useCameraPermission,
  usePhotoOutput,
} from 'react-native-vision-camera';
import Geolocation from '@react-native-community/geolocation';
import { useSkyCapture } from '../hooks/useSkyCapture';

export function SkyCaptureScreen() {
  const device = useCameraDevice('back');
  const { hasPermission, requestPermission } = useCameraPermission();
  const photoOutput = usePhotoOutput();

  // cameraRef を外し、photoOutput を引数に渡す
  const {
    isCapturing,
    captureResult,
    errorMessage,
    captureSky,
    resetCapture,
  } = useSkyCapture(photoOutput);

  useEffect(() => {
    (async () => {
      await requestPermission();
      Geolocation.requestAuthorization();
    })();
  }, [requestPermission]);
  // ...

  if (!hasPermission) {
    return (
      <View style={styles.center}>
        <Text style={styles.statusText}>カメラの権限を許可してください。</Text>
      </View>
    );
  }

  if (!device) {
    return (
      <View style={styles.center}>
        <ActivityIndicator />
        <Text style={styles.statusText}>カメラを初期化しています...</Text>
      </View>
    );
  }

  if (captureResult) {
    return (
      <View style={styles.container}>
        <Image source={{ uri: captureResult.photoUri }} style={styles.preview} />
        <Text style={styles.metaText}>
          撮影時刻 (UTC): {captureResult.capturedAtIso}
        </Text>
        <Text style={styles.metaText}>時間帯: {captureResult.timeSlot}</Text>
        <Text style={styles.metaText}>
          現在地:{' '}
          {captureResult.coordinate
            ? `${captureResult.coordinate.latitude.toFixed(5)}, ${captureResult.coordinate.longitude.toFixed(5)}`
            : '未取得'}
        </Text>
        {errorMessage ? (
          <Text style={styles.errorText}>{errorMessage}</Text>
        ) : null}
        <View style={styles.actions}>
          <Button title="撮り直す" onPress={resetCapture} />
          <Button
            title="この空を投稿する（R2/APIへ）"
            onPress={() => {
              // 次のステップ：署名付きURL取得 -> R2アップロード -> 投稿API送信
              console.log('Submit payload:', captureResult);
            }}
          />
        </View>
      </View>
    );
  }

  return (
    <View style={styles.container}>
      <Camera
        style={styles.camera}
        device={device}
        isActive={true}
        outputs={[photoOutput]}
      />
      {errorMessage ? (
        <Text style={styles.errorText}>{errorMessage}</Text>
      ) : null}
      <View style={styles.shutterArea}>
        <Button
          title={isCapturing ? '撮影・取得中...' : '空を撮影する'}
          onPress={captureSky}
          disabled={isCapturing}
        />
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  container: { flex: 1, backgroundColor: '#000' },
  center: {
    flex: 1,
    justifyContent: 'center',
    alignItems: 'center',
    backgroundColor: '#000',
  },
  statusText: { color: '#fff', marginTop: 8 },
  camera: { flex: 1 },
  preview: { flex: 1, resizeMode: 'cover' },
  metaText: { color: '#fff', paddingHorizontal: 16, paddingVertical: 4 },
  errorText: { color: '#ff8a80', paddingHorizontal: 16, paddingVertical: 6 },
  shutterArea: { padding: 20, backgroundColor: '#111' },
  actions: {
    flexDirection: 'row',
    justifyContent: 'space-around',
    padding: 16,
    backgroundColor: '#111',
  },
});