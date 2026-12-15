// 投稿する写真を選ぶ
// アプリ：カメラで撮影（ライブラリからも選べる）、Web：ファイルを選ぶ

import * as ImagePicker from 'expo-image-picker';
import { Platform } from 'react-native';

import type { PickedImage } from './types';

export type PickSource = 'camera' | 'library';

/** カメラはアプリのみ（Webではファイル選択になる） */
export const canUseCamera = Platform.OS !== 'web';

function guessMimeType(uri: string): string {
  const path = uri.split('?')[0].toLowerCase();
  if (path.endsWith('.png')) return 'image/png';
  if (path.endsWith('.webp')) return 'image/webp';
  if (path.endsWith('.heic') || path.endsWith('.heif')) return 'image/heic';
  return 'image/jpeg';
}

/** 写真を選ぶ。キャンセルしたら null。権限が無ければ Error を投げる */
export async function pickImage(source: PickSource): Promise<PickedImage | null> {
  const options: ImagePicker.ImagePickerOptions = {
    mediaTypes: ['images'],
    quality: 0.8, // JPEGで保存し直してサイズを抑える（アプリのみ）
    exif: false,
  };

  let result: ImagePicker.ImagePickerResult;
  if (source === 'camera') {
    const permission = await ImagePicker.requestCameraPermissionsAsync();
    if (!permission.granted) {
      throw new Error('カメラの使用が許可されていません。設定アプリから許可してください。');
    }
    result = await ImagePicker.launchCameraAsync(options);
  } else {
    result = await ImagePicker.launchImageLibraryAsync(options);
  }

  if (result.canceled || result.assets.length === 0) {
    return null;
  }

  const asset = result.assets[0];
  return {
    uri: asset.uri,
    mimeType: asset.mimeType ?? asset.file?.type ?? guessMimeType(asset.uri),
    width: asset.width,
    height: asset.height,
  };
}
