// ユーザー検索画面：ユーザー名や表示名でフォローしたい人を探す
import { useState } from 'react';
import { ActivityIndicator, FlatList, StyleSheet, Text, TextInput, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { SignedInOnly } from '../features/auth/SignedInOnly';
import { UserRow } from '../features/follows/components/UserRow';
import { useUserSearch } from '../features/follows/useUserSearch';
import { Icon } from '../shared/components/Icon';
import { ScreenHeader } from '../shared/components/ScreenHeader';
import { colors } from '../shared/theme/colors';

export default function SearchScreen() {
  return (
    <SignedInOnly>
      <UserSearch />
    </SignedInOnly>
  );
}

function UserSearch() {
  const search = useUserSearch();
  const [focused, setFocused] = useState(false);

  const empty = search.normalized === '' ? (
    <Text style={styles.message}>ユーザー名（@sky_lover）や名前で探せます。</Text>
  ) : search.searching ? (
    <ActivityIndicator color={colors.subText} style={styles.loading} />
  ) : search.error ? undefined : (
    <Text style={styles.message}>「{search.normalized}」に一致するユーザーは見つかりませんでした。</Text>
  );

  return (
    <SafeAreaView style={styles.safeArea} edges={['top', 'left', 'right']}>
      <ScreenHeader title="ユーザーを探す" />
      <View style={styles.searchArea}>
        <View style={[styles.searchBar, focused && styles.searchBarFocused]}>
          <Icon name="search" color={colors.subText} />
          <TextInput
            value={search.query}
            onChangeText={search.setQuery}
            onFocus={() => setFocused(true)}
            onBlur={() => setFocused(false)}
            placeholder="ユーザー名・名前"
            placeholderTextColor={colors.subText}
            autoFocus
            autoCapitalize="none"
            autoCorrect={false}
            returnKeyType="search"
            clearButtonMode="while-editing"
            maxLength={50}
            style={styles.input}
            accessibilityLabel="ユーザーを検索"
          />
        </View>
      </View>

      {search.error ? (
        <View style={styles.errorBox} accessibilityRole="alert">
          <Text style={styles.errorText}>{search.error}</Text>
        </View>
      ) : null}

      <FlatList
        data={search.normalized === '' ? [] : search.results}
        keyExtractor={(item) => item.id}
        renderItem={({ item }) => (
          <UserRow
            user={item}
            busy={search.pendingIds.has(item.id)}
            onToggleFollow={search.toggleFollow}
            note={item.is_followed_by ? 'フォローされています' : undefined}
          />
        )}
        ListEmptyComponent={empty}
        keyboardShouldPersistTaps="handled"
        contentContainerStyle={styles.list}
      />
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  safeArea: {
    flex: 1,
    backgroundColor: colors.background,
  },
  searchBar: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 10,
    paddingHorizontal: 16,
    backgroundColor: colors.fill,
    borderRadius: 26,
    borderWidth: 2,
    borderColor: 'transparent',
  },
  // フォーカスは入力欄の四角い枠ではなく、丸い検索バー全体で示す
  searchBarFocused: {
    borderColor: colors.primary,
  },
  input: {
    flex: 1,
    height: 48,
    outlineStyle: 'solid', // Web標準の 'auto' のままだと幅0が効かない
    outlineWidth: 0,
    fontSize: 16,
    color: colors.text,
  },
  list: {
    width: '100%',
    maxWidth: 520,
    alignSelf: 'center',
    paddingBottom: 48,
  },
  message: {
    textAlign: 'center',
    color: colors.subText,
    fontSize: 14,
    paddingVertical: 48,
    paddingHorizontal: 24,
  },
  errorBox: {
    width: '100%',
    maxWidth: 520,
    alignSelf: 'center',
    backgroundColor: colors.errorBackground,
    borderRadius: 12,
    padding: 12,
    marginBottom: 8,
  },
  errorText: {
    color: colors.error,
    fontSize: 14,
  },
  loading: {
    marginVertical: 24,
  },
  searchArea: {
    width: '100%',
    maxWidth: 520,
    alignSelf: 'center',
    paddingHorizontal: 20,
    paddingVertical: 8,
  },
});
