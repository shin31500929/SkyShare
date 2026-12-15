// Xログインのリダイレクト先（http://localhost:8081/oauth/x、skyshare://oauth/x）
// Webのポップアップは _layout.tsx で処理済み。それ以外で開かれたらトップへ戻す
import { Redirect } from 'expo-router';

export default function XOAuthCallback() {
  return <Redirect href="/" />;
}
