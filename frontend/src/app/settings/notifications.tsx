// 通知の設定画面
import { useEffect, useState } from 'react';
import { ActivityIndicator, ScrollView, StyleSheet, Switch, Text, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { ApiError } from '../../features/auth/authApi';
import { useAuth } from '../../features/auth/AuthProvider';
import { SignedInOnly } from '../../features/auth/SignedInOnly';
import {
  getNotificationSettings,
  updateNotificationSettings,
  type NotificationSettings,
} from '../../features/notifications/notificationsApi';
import { pushSupported, registerForPush, type PushStatus } from '../../features/notifications/push';
import { TIME_SLOT_LABELS } from '../../features/posts/skyLabels';
import { ScreenHeader } from '../../shared/components/ScreenHeader';
import { colors } from '../../shared/theme/colors';

export default function NotificationSettingsScreen() {
  return (
    <SignedInOnly>
      <Settings />
    </SignedInOnly>
  );
}

function Settings() {
  const { authorizedRequest } = useAuth();
  const [settings, setSettings] = useState<NotificationSettings | null>(null);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [pushStatus, setPushStatus] = useState<PushStatus | null>(pushSupported ? null : 'unsupported');

  useEffect(() => {
    getNotificationSettings(authorizedRequest)
      .then((loaded) => {
        setSettings(loaded);
        // この端末に届く状態か確認する（許可はまだ求めない）
        if (loaded.time_slots && pushSupported) {
          registerForPush(authorizedRequest, false).then(setPushStatus);
        }
      })
      .catch((err) => setError(toMessage(err, '設定を読み込めませんでした')));
  }, [authorizedRequest]);

  const toggleTimeSlots = async (value: boolean) => {
    if (!settings) return;
    const previous = settings;
    setSettings({ ...settings, time_slots: value }); // 先に表示を切り替える
    setSaving(true);
    setError(null);
    try {
      setSettings(await updateNotificationSettings(authorizedRequest, { time_slots: value }));
      // オンにしたら、この端末で通知を受け取れるようにする（ここで通知の許可を聞く）
      if (value && pushSupported) {
        setPushStatus(await registerForPush(authorizedRequest, true));
      }
    } catch (err) {
      setSettings(previous);
      setError(toMessage(err, '設定を保存できませんでした'));
    } finally {
      setSaving(false);
    }
  };

  return (
    <SafeAreaView style={styles.safeArea} edges={['top', 'left', 'right']}>
      <ScreenHeader title="通知" />
      <ScrollView contentContainerStyle={styles.content}>
        {settings ? (
          <View style={styles.card}>
            <View style={styles.row}>
              <View style={styles.flex}>
                <Text style={styles.label}>時間帯の通知</Text>
                <Text style={styles.hint}>空を撮るタイミングをお知らせします</Text>
              </View>
              <Switch
                value={settings.time_slots}
                onValueChange={toggleTimeSlots}
                disabled={saving}
                accessibilityLabel="時間帯の通知"
              />
            </View>
            <View style={styles.slots}>
              {(Object.keys(TIME_SLOT_LABELS) as (keyof typeof TIME_SLOT_LABELS)[]).map((key) => {
                const slot = TIME_SLOT_LABELS[key];
                return (
                  <Text key={key} style={styles.slot}>
                    {slot.emoji} {slot.label}：{slot.rule}
                  </Text>
                );
              })}
            </View>
            {pushStatus && pushStatus !== 'registered' && (settings.time_slots || pushStatus === 'unsupported') ? (
              <Text style={styles.warning}>{PUSH_STATUS_TEXT[pushStatus]}</Text>
            ) : null}
            <Text style={styles.hint}>通知をオフにしても、時間帯の中ならいつも通り投稿できます。</Text>
          </View>
        ) : error ? null : (
          <ActivityIndicator color={colors.sky} style={styles.loading} />
        )}

        {error ? (
          <View style={styles.errorBox} accessibilityRole="alert">
            <Text style={styles.errorText}>{error}</Text>
          </View>
        ) : null}
      </ScrollView>
    </SafeAreaView>
  );
}

const PUSH_STATUS_TEXT: Record<Exclude<PushStatus, 'registered'>, string> = {
  unsupported: 'Web版には通知が届きません。スマホのアプリで同じアカウントにログインすると受け取れます。',
  denied: 'この端末では通知が許可されていません。端末の「設定」から SkyShare の通知をオンにしてください。',
  'not-asked': 'この端末ではまだ通知を受け取れません。一度オフにしてからオンにすると、通知の許可を求めます。',
  'no-project': 'アプリの通知の設定（EASのプロジェクトID）がまだ完了していないため、通知を受け取れません。',
  failed: 'この端末を通知先に登録できませんでした。時間をおいて開き直してください。',
};

function toMessage(err: unknown, fallback: string): string {
  if (err instanceof ApiError) {
    return err.status === 0 || err.status === 401 ? err.message : `${fallback} (${err.status})`;
  }
  return err instanceof Error ? err.message : fallback;
}

const styles = StyleSheet.create({
  safeArea: {
    flex: 1,
    backgroundColor: colors.background,
  },
  flex: {
    flex: 1,
  },
  content: {
    width: '100%',
    maxWidth: 520,
    alignSelf: 'center',
    padding: 16,
    gap: 12,
  },
  card: {
    backgroundColor: colors.surface,
    borderRadius: 16,
    borderWidth: 1,
    borderColor: colors.border,
    padding: 16,
    gap: 12,
  },
  row: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 12,
  },
  label: {
    fontSize: 16,
    fontWeight: '700',
    color: colors.text,
  },
  hint: {
    fontSize: 13,
    lineHeight: 19,
    color: colors.subText,
  },
  warning: {
    fontSize: 13,
    lineHeight: 19,
    color: '#8A5A00',
    backgroundColor: '#FFF6E5',
    borderRadius: 10,
    padding: 10,
  },
  slots: {
    gap: 4,
    backgroundColor: colors.background,
    borderRadius: 12,
    padding: 12,
  },
  slot: {
    fontSize: 13,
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
  loading: {
    marginVertical: 24,
  },
});
