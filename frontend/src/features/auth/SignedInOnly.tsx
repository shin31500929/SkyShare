import { Redirect } from 'expo-router';
import type { ReactNode } from 'react';

import { CenteredMessage } from '../../shared/components/CenteredMessage';
import { useAuth } from './AuthProvider';

/** ログイン中だけ中身を表示し、未ログインならログイン画面へ移動する */
export function SignedInOnly({ children }: { children: ReactNode }) {
  const { state } = useAuth();

  if (state.status === 'loading') {
    return <CenteredMessage />;
  }
  if (state.status === 'signedOut') {
    return <Redirect href="/login" />;
  }
  return <>{children}</>;
}
