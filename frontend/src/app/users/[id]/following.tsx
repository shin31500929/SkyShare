// ユーザーのフォロー中一覧
import { useLocalSearchParams } from 'expo-router';

import { SignedInOnly } from '../../../features/auth/SignedInOnly';
import { FollowListScreen } from '../../../features/follows/components/FollowListScreen';

export default function FollowingScreen() {
  const { id } = useLocalSearchParams<{ id: string }>();
  return (
    <SignedInOnly>
      <FollowListScreen key={id} userId={id} kind="following" />
    </SignedInOnly>
  );
}
