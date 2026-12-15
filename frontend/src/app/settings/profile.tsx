// 自分のプロフィール（ユーザー名・表示名・自己紹介）を編集する画面
import { useState, type ReactNode } from 'react';
import {
  ActivityIndicator,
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
import { SignedInOnly } from '../../features/auth/SignedInOnly';
import type { User } from '../../features/auth/types';
import {
  countChars,
  isTemporaryUsername,
  MAX_BIO_LENGTH,
  MAX_DISPLAY_NAME_LENGTH,
  toProfileErrorMessage,
  updateMyProfile,
  validateProfile,
  type ProfileInput,
} from '../../features/profile/profileApi';
import { goBack } from '../../shared/components/ScreenHeader';
import { colors } from '../../shared/theme/colors';

export default function EditProfileScreen() {
  return (
    <SignedInOnly>
      <EditProfileForm />
    </SignedInOnly>
  );
}

function EditProfileForm() {
  const { state, authorizedRequest, updateUser } = useAuth();
  const user = state.status === 'signedIn' ? state.user : null;

  // 仮のユーザー名のときは、空欄から入力してもらう
  const [username, setUsername] = useState(user && !isTemporaryUsername(user.username) ? user.username : '');
  const [displayName, setDisplayName] = useState(user?.display_name ?? '');
  const [bio, setBio] = useState(user?.bio ?? '');
  const [touched, setTouched] = useState(false);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  if (!user) return null;

  const fieldErrors = validateProfile({ username, display_name: displayName, bio });
  const hasErrors = Object.keys(fieldErrors).length > 0;
  const changes = diff(user, { username, display_name: displayName, bio });
  const canSave = !saving && !hasErrors && Object.keys(changes).length > 0;

  const save = async () => {
    setTouched(true);
    if (!canSave) return;
    setSaving(true);
    setError(null);
    try {
      const updated = await updateMyProfile(authorizedRequest, changes);
      updateUser(updated);
      goBack();
    } catch (err) {
      setError(toProfileErrorMessage(err));
      setSaving(false);
    }
  };

  // 入力を始めるまでは「必須」エラーを出さない
  const show = (key: keyof typeof fieldErrors, value: string) =>
    touched || value !== '' ? fieldErrors[key] : undefined;

  return (
    <SafeAreaView style={styles.safeArea}>
      <View style={styles.topBar}>
        <Pressable accessibilityRole="button" onPress={goBack} disabled={saving} style={styles.textButton}>
          <Text style={styles.cancelText}>キャンセル</Text>
        </Pressable>
        <Text style={styles.title}>プロフィール編集</Text>
        <Pressable
          accessibilityRole="button"
          onPress={save}
          disabled={!canSave}
          style={({ pressed }) => [styles.submit, !canSave && styles.disabled, pressed && styles.pressed]}
        >
          {saving ? <ActivityIndicator color="#FFFFFF" /> : <Text style={styles.submitText}>保存</Text>}
        </Pressable>
      </View>

      <KeyboardAvoidingView style={styles.flex} behavior={Platform.OS === 'ios' ? 'padding' : undefined}>
        <ScrollView contentContainerStyle={styles.content} keyboardShouldPersistTaps="handled">
          <Field
            label="ユーザー名"
            hint={
              isTemporaryUsername(user.username)
                ? `今は仮の名前（@${user.username}）です。半角英数字と _ で3〜30文字`
                : '半角英数字と _ で3〜30文字'
            }
            error={show('username', username)}
          >
            <View style={styles.usernameInput}>
              <Text style={styles.at}>@</Text>
              <TextInput
                value={username}
                onChangeText={setUsername}
                placeholder="sky_lover"
                placeholderTextColor={colors.subText}
                autoCapitalize="none"
                autoCorrect={false}
                maxLength={30}
                editable={!saving}
                style={[styles.input, styles.flex, styles.inputBare]}
                accessibilityLabel="ユーザー名"
              />
            </View>
          </Field>

          <Field
            label="表示名"
            hint="タイムラインに表示される名前です"
            error={show('display_name', displayName)}
            counter={`${countChars(displayName)} / ${MAX_DISPLAY_NAME_LENGTH}`}
          >
            <TextInput
              value={displayName}
              onChangeText={setDisplayName}
              placeholder="そら"
              placeholderTextColor={colors.subText}
              editable={!saving}
              style={styles.input}
              accessibilityLabel="表示名"
            />
          </Field>

          <Field
            label="自己紹介（任意）"
            error={fieldErrors.bio}
            counter={`${countChars(bio)} / ${MAX_BIO_LENGTH}`}
          >
            <TextInput
              value={bio}
              onChangeText={setBio}
              placeholder="好きな空や、よく撮る場所など"
              placeholderTextColor={colors.subText}
              multiline
              editable={!saving}
              style={[styles.input, styles.bioInput]}
              accessibilityLabel="自己紹介"
            />
          </Field>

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

/** 変更された項目だけを送る */
function diff(user: User, input: Required<ProfileInput>): ProfileInput {
  const changes: ProfileInput = {};
  const username = input.username.trim();
  const displayName = input.display_name.trim();
  const bio = input.bio.trim();
  if (username !== user.username) changes.username = username;
  if (displayName !== user.display_name) changes.display_name = displayName;
  if (bio !== user.bio) changes.bio = bio;
  return changes;
}

function Field({
  label,
  hint,
  error,
  counter,
  children,
}: {
  label: string;
  hint?: string;
  error?: string;
  counter?: string;
  children: ReactNode;
}) {
  return (
    <View style={styles.field}>
      <View style={styles.labelRow}>
        <Text style={styles.label}>{label}</Text>
        {counter ? <Text style={[styles.hint, error ? styles.errorHint : null]}>{counter}</Text> : null}
      </View>
      {children}
      {error ? (
        <Text style={[styles.hint, styles.errorHint]}>{error}</Text>
      ) : hint ? (
        <Text style={styles.hint}>{hint}</Text>
      ) : null}
    </View>
  );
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
    paddingHorizontal: 12,
    paddingVertical: 8,
    borderBottomWidth: 1,
    borderBottomColor: colors.border,
    backgroundColor: colors.surface,
  },
  textButton: {
    paddingVertical: 8,
    paddingHorizontal: 4,
    minWidth: 80,
  },
  cancelText: {
    fontSize: 15,
    color: colors.subText,
  },
  title: {
    fontSize: 16,
    fontWeight: '700',
    color: colors.text,
  },
  submit: {
    minWidth: 80,
    alignItems: 'center',
    backgroundColor: colors.sky,
    borderRadius: 999,
    paddingHorizontal: 16,
    paddingVertical: 8,
  },
  submitText: {
    color: '#FFFFFF',
    fontSize: 15,
    fontWeight: '700',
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
    padding: 16,
    gap: 20,
  },
  field: {
    gap: 6,
  },
  labelRow: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    alignItems: 'baseline',
  },
  label: {
    fontSize: 14,
    fontWeight: '700',
    color: colors.text,
  },
  input: {
    backgroundColor: colors.surface,
    borderWidth: 1,
    borderColor: colors.border,
    borderRadius: 12,
    paddingHorizontal: 12,
    paddingVertical: 10,
    fontSize: 16,
    color: colors.text,
  },
  usernameInput: {
    flexDirection: 'row',
    alignItems: 'center',
    backgroundColor: colors.surface,
    borderWidth: 1,
    borderColor: colors.border,
    borderRadius: 12,
    paddingLeft: 12,
  },
  at: {
    fontSize: 16,
    color: colors.subText,
  },
  inputBare: {
    borderWidth: 0,
    paddingLeft: 2,
  },
  bioInput: {
    minHeight: 110,
    textAlignVertical: 'top',
  },
  hint: {
    fontSize: 12,
    color: colors.subText,
  },
  errorHint: {
    color: colors.error,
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
