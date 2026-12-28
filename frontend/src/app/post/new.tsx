// 空の写真を投稿する画面
import { Redirect, router } from 'expo-router';
import { useEffect, useState } from 'react';
import {
  ActivityIndicator,
  Image,
  KeyboardAvoidingView,
  Platform,
  Pressable,
  ScrollView,
  StyleSheet,
  Text,
  TextInput,
  View,
} from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { useAuth } from '../../features/auth/AuthProvider';
import { getCurrentLocation, type Coordinate } from '../../features/posts/currentLocation';
import { canUseCamera, pickImage, type PickSource } from '../../features/posts/pickImage';
import { TimeSlotBanner } from '../../features/posts/components/TimeSlotBanner';
import {
  getCurrentTimeSlot,
  MAX_CAPTION_LENGTH,
  publishPost,
  toPostErrorMessage,
} from '../../features/posts/postsApi';
import type { LocationSharing, PickedImage, TimeSlotStatus } from '../../features/posts/types';
import { CenteredMessage } from '../../shared/components/CenteredMessage';
import { Icon } from '../../shared/components/Icon';
import { Toggle } from '../../shared/components/Toggle';
import { colors } from '../../shared/theme/colors';

type LocationState = { status: 'off' } | { status: 'loading' } | { status: 'ok'; coord: Coordinate } | { status: 'failed' };

const SHARING_OPTIONS: { value: LocationSharing; label: string; note: string }[] = [
  { value: 'approximate', label: 'だいたい', note: '地図には、約1km以内でずらした位置が出ます' },
  { value: 'exact', label: '正確', note: '地図に正確な位置が出ます。自宅の近くでは避けてください' },
  { value: 'private', label: '出さない', note: '地図には出ません。正確な位置はあなたにだけ表示されます' },
];

export default function NewPostScreen() {
  const { state } = useAuth();

  if (state.status === 'loading') {
    return <CenteredMessage />;
  }
  if (state.status === 'signedOut') {
    return <Redirect href="/login" />;
  }
  return <NewPostForm />;
}

function goBack() {
  if (router.canGoBack()) {
    router.back();
  } else {
    router.replace('/');
  }
}

function NewPostForm() {
  const { authorizedRequest } = useAuth();
  const [image, setImage] = useState<PickedImage | null>(null);
  const [capturedAt, setCapturedAt] = useState<Date | null>(null);
  const [caption, setCaption] = useState('');
  const [attachLocation, setAttachLocation] = useState(true);
  const [location, setLocation] = useState<LocationState>({ status: 'off' });
  const [locationSharing, setLocationSharing] = useState<LocationSharing>('approximate');
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  // 「位置情報を付ける」がONなら現在地を取得する（日の出・日の入りの判定と天気に使う）
  useEffect(() => {
    if (!attachLocation) {
      setLocation({ status: 'off' });
      return;
    }
    let cancelled = false;
    setLocation({ status: 'loading' });
    getCurrentLocation().then((coord) => {
      if (!cancelled) setLocation(coord ? { status: 'ok', coord } : { status: 'failed' });
    });
    return () => {
      cancelled = true;
    };
  }, [attachLocation]);

  // 今が投稿できる時間帯かを聞く（位置が決まったら・1分ごとに更新）
  const [slotStatus, setSlotStatus] = useState<TimeSlotStatus | null>(null);
  const [slotError, setSlotError] = useState<string | null>(null);
  const coord = location.status === 'ok' ? location.coord : null;
  const latitude = coord?.latitude;
  const longitude = coord?.longitude;
  useEffect(() => {
    if (location.status === 'loading') return;
    let cancelled = false;
    const at = latitude !== undefined && longitude !== undefined ? { latitude, longitude } : null;
    const load = () =>
      getCurrentTimeSlot(authorizedRequest, at)
        .then((status) => {
          if (cancelled) return;
          setSlotStatus(status);
          setSlotError(null);
        })
        .catch(() => {
          if (!cancelled) setSlotError('時間帯を確認できませんでした（投稿時にサーバーで確認します）。');
        });
    load();
    const timer = setInterval(load, 60_000);
    return () => {
      cancelled = true;
      clearInterval(timer);
    };
  }, [authorizedRequest, location.status, latitude, longitude]);

  const choose = async (source: PickSource) => {
    setError(null);
    try {
      const picked = await pickImage(source);
      if (picked) {
        setImage(picked);
        // 撮影（選択）した時刻を撮影日時として送る
        setCapturedAt(new Date());
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : '写真を選べませんでした。');
    }
  };

  const submit = async () => {
    if (!image || !capturedAt || submitting) return;
    setSubmitting(true);
    setError(null);
    try {
      await publishPost(authorizedRequest, {
        image,
        caption,
        capturedAt,
        location: attachLocation && location.status === 'ok' ? location.coord : null,
        locationSharing,
      });
      goBack();
    } catch (err) {
      setError(toPostErrorMessage(err, '投稿できませんでした'));
      setSubmitting(false);
    }
  };

  const captionTooLong = caption.length > MAX_CAPTION_LENGTH;
  // 時間帯の外なら投稿できない（確認に失敗したときはサーバーに任せる）
  const outsideSlot = slotStatus !== null && slotStatus.current === null && slotError === null;
  const canSubmit = !!image && !submitting && !captionTooLong && location.status !== 'loading' && !outsideSlot;

  return (
    <SafeAreaView style={styles.safeArea}>
      <View style={styles.topBar}>
        <Pressable accessibilityRole="button" onPress={goBack} disabled={submitting} style={styles.textButton}>
          <Text style={styles.cancelText}>キャンセル</Text>
        </Pressable>
        <Text style={styles.title}>空を投稿</Text>
        <Pressable
          accessibilityRole="button"
          onPress={submit}
          disabled={!canSubmit}
          style={({ pressed }) => [styles.submit, !canSubmit && styles.disabled, pressed && styles.pressed]}
        >
          {submitting ? <ActivityIndicator color="#FFFFFF" /> : <Text style={styles.submitText}>投稿する</Text>}
        </Pressable>
      </View>

      <KeyboardAvoidingView style={styles.flex} behavior={Platform.OS === 'ios' ? 'padding' : undefined}>
        <ScrollView contentContainerStyle={styles.content} keyboardShouldPersistTaps="handled">
          <TimeSlotBanner status={slotStatus} error={slotError} hasLocation={coord !== null} />
          {image ? (
            <View style={styles.previewWrap}>
              <Image source={{ uri: image.uri }} style={styles.preview} resizeMode="cover" accessibilityLabel="選んだ写真" />
              <Pressable
                accessibilityRole="button"
                onPress={() => choose(canUseCamera ? 'camera' : 'library')}
                disabled={submitting}
                style={styles.changeButton}
              >
                <Text style={styles.changeText}>{canUseCamera ? '撮り直す' : '写真を変える'}</Text>
              </Pressable>
            </View>
          ) : (
            <View style={styles.pickArea}>
              <Icon name="camera" />
              <Text style={styles.pickText}>今の空を撮ってシェアしよう</Text>
              {canUseCamera ? (
                <Pressable accessibilityRole="button" onPress={() => choose('camera')} style={styles.pickButton}>
                  <Text style={styles.pickButtonText}>カメラで撮る</Text>
                </Pressable>
              ) : null}
              <Pressable
                accessibilityRole="button"
                onPress={() => choose('library')}
                style={canUseCamera ? styles.pickButtonSecondary : styles.pickButton}
              >
                <Text style={canUseCamera ? styles.pickButtonSecondaryText : styles.pickButtonText}>
                  {canUseCamera ? 'ライブラリから選ぶ' : '写真を選ぶ'}
                </Text>
              </Pressable>
              <Text style={styles.hint}>JPEG・PNG・WebP（10MBまで）</Text>
            </View>
          )}

          <View style={styles.field}>
            <TextInput
              value={caption}
              onChangeText={setCaption}
              placeholder="ひとこと（任意）"
              placeholderTextColor={colors.subText}
              multiline
              editable={!submitting}
              style={styles.input}
              accessibilityLabel="ひとこと"
            />
            <Text style={[styles.counter, captionTooLong && styles.counterOver]}>
              {caption.length} / {MAX_CAPTION_LENGTH}
            </Text>
          </View>

          <View style={styles.locationRow}>
            <View style={styles.flex}>
              <Text style={styles.locationLabel}>位置情報を付ける</Text>
              <Text style={styles.hint}>{locationNote(location, attachLocation)}</Text>
            </View>
            <Toggle value={attachLocation} onValueChange={setAttachLocation} disabled={submitting} />
          </View>

          {attachLocation && location.status !== 'failed' ? (
            <View style={styles.sharing}>
              <Text style={styles.locationLabel}>地図での公開</Text>
              <View style={styles.sharingOptions} accessibilityRole="radiogroup">
                {SHARING_OPTIONS.map((option) => {
                  const selected = option.value === locationSharing;
                  return (
                    <Pressable
                      key={option.value}
                      accessibilityRole="radio"
                      accessibilityState={{ checked: selected }}
                      disabled={submitting}
                      onPress={() => setLocationSharing(option.value)}
                      style={[styles.sharingOption, selected && styles.sharingOptionSelected]}
                    >
                      <Text style={[styles.sharingText, selected && styles.sharingTextSelected]}>{option.label}</Text>
                    </Pressable>
                  );
                })}
              </View>
              <Text style={styles.hint}>{SHARING_OPTIONS.find((o) => o.value === locationSharing)?.note}</Text>
            </View>
          ) : null}

          {error ? (
            <View style={styles.errorBox} accessibilityRole="alert">
              <Text style={styles.errorText}>{error}</Text>
            </View>
          ) : null}
        </ScrollView>
      </KeyboardAvoidingView>
    </SafeAreaView>
  );
}

function locationNote(location: LocationState, attach: boolean): string {
  if (!attach) return '位置情報なしで投稿します（天気は付きません。投稿できるのは昼・夜の時間帯だけになります）';
  switch (location.status) {
    case 'loading':
      return '現在地を取得しています…';
    case 'ok':
      return '現在地から日の出・日の入りと天気を調べます';
    case 'failed':
      return '現在地を取得できませんでした（位置情報なしで投稿されます）';
    default:
      return '';
  }
}

const styles = StyleSheet.create({
  safeArea: {
    flex: 1,
    backgroundColor: colors.background,
  },
  flex: {
    flex: 1,
  },
  topBar: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    paddingHorizontal: 16,
    minHeight: 56,
    backgroundColor: colors.surface,
  },
  title: {
    fontSize: 16,
    fontWeight: '700',
    color: colors.text,
  },
  textButton: {
    minWidth: 88,
    minHeight: 44,
    justifyContent: 'center',
  },
  cancelText: {
    fontSize: 15,
    color: colors.subText,
  },
  submit: {
    height: 40,
    minWidth: 88,
    paddingHorizontal: 18,
    borderRadius: 20,
    backgroundColor: colors.primary,
    alignItems: 'center',
    justifyContent: 'center',
  },
  submitText: {
    color: '#FFFFFF',
    fontWeight: '700',
    fontSize: 14,
  },
  disabled: {
    opacity: 0.4,
  },
  pressed: {
    opacity: 0.8,
  },
  content: {
    width: '100%',
    maxWidth: 520,
    alignSelf: 'center',
    padding: 20,
    paddingTop: 8,
    gap: 20,
  },
  sharing: {
    gap: 10,
  },
  sharingOptions: {
    flexDirection: 'row',
    gap: 8,
  },
  sharingOption: {
    flex: 1,
    minHeight: 44,
    alignItems: 'center',
    justifyContent: 'center',
    borderRadius: 22,
    backgroundColor: colors.fill,
  },
  sharingOptionSelected: {
    backgroundColor: colors.primary,
  },
  sharingText: {
    fontSize: 14,
    fontWeight: '600',
    color: colors.text,
  },
  sharingTextSelected: {
    color: colors.onPrimary,
  },
  previewWrap: {
    borderRadius: 16,
    overflow: 'hidden',
    backgroundColor: colors.border,
  },
  preview: {
    width: '100%',
    aspectRatio: 4 / 5,
  },
  changeButton: {
    position: 'absolute',
    right: 12,
    bottom: 12,
    minHeight: 44,
    justifyContent: 'center',
    paddingHorizontal: 18,
    borderRadius: 22,
    backgroundColor: 'rgba(6, 10, 24, 0.72)',
  },
  changeText: {
    color: '#FFFFFF',
    fontWeight: '600',
    fontSize: 13,
  },
  pickArea: {
    aspectRatio: 4 / 5,
    borderRadius: 16,
    backgroundColor: colors.fill,
    alignItems: 'center',
    justifyContent: 'center',
    gap: 14,
    padding: 24,
  },
  pickText: {
    fontSize: 17,
    fontWeight: '600',
    color: colors.text,
    marginBottom: 6,
  },
  pickButton: {
    height: 48,
    paddingHorizontal: 28,
    borderRadius: 24,
    backgroundColor: colors.primary,
    alignItems: 'center',
    justifyContent: 'center',
  },
  pickButtonText: {
    color: '#FFFFFF',
    fontWeight: '700',
    fontSize: 15,
  },
  pickButtonSecondary: {
    height: 48,
    paddingHorizontal: 28,
    borderRadius: 24,
    alignItems: 'center',
    justifyContent: 'center',
  },
  pickButtonSecondaryText: {
    color: colors.text,
    fontWeight: '700',
    fontSize: 15,
  },
  hint: {
    fontSize: 13,
    lineHeight: 19,
    color: colors.subText,
  },
  field: {
    backgroundColor: colors.fill,
    borderRadius: 16,
    padding: 16,
  },
  input: {
    minHeight: 72,
    fontSize: 15,
    lineHeight: 22,
    color: colors.text,
    textAlignVertical: 'top',
  },
  counter: {
    alignSelf: 'flex-end',
    fontSize: 12,
    color: colors.subText,
  },
  counterOver: {
    color: colors.error,
  },
  locationRow: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 12,
  },
  locationLabel: {
    fontSize: 15,
    color: colors.text,
  },
  errorBox: {
    backgroundColor: colors.errorBackground,
    borderRadius: 12,
    padding: 12,
  },
  errorText: {
    color: colors.error,
    fontSize: 14,
  },
});
