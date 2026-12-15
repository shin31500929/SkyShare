// Googleログインのリダイレクト先（http://localhost:8081/oauth/google）
// Webのポップアップは _layout.tsx で処理済み。それ以外で開かれたらトップへ戻す
import { Redirect } from 'expo-router';

export default function GoogleOAuthCallback() {
  return <Redirect href="/" />;
}
