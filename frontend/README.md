# SkyShare frontend

Expo（React Native + TypeScript）のアプリです。iOS / Android / Web で動きます。
画面は `src/app/`（Expo Router）、機能ごとのコードは `src/features/` にあります。

## ブラウザで動かす（http://localhost:8081）

1. 依存関係を入れる

   ```sh
   cd frontend
   npm install
   ```

2. `.env.example` を `.env` にコピーして、クライアントIDを入れる

   ```sh
   cp .env.example .env
   ```

   | 変数 | 値 |
   | --- | --- |
   | `EXPO_PUBLIC_API_BASE_URL` | `http://localhost:8080` |
   | `EXPO_PUBLIC_GOOGLE_WEB_CLIENT_ID` | Google Cloud の「ウェブ アプリケーション」OAuthクライアントID |
   | `EXPO_PUBLIC_X_CLIENT_ID` | X の OAuth 2.0 Client ID |

   `EXPO_PUBLIC_` の値はアプリに埋め込まれて誰でも見られます。X の Client Secret はここに書かず、バックエンドの `.env` だけに置いてください。

3. バックエンド（`backend/.env`）を合わせる

   ```sh
   CORS_ALLOWED_ORIGINS=http://localhost:8081
   GOOGLE_CLIENT_IDS=<上と同じWebクライアントID>   # iOS/Android用があればカンマ区切りで追加
   X_CLIENT_ID=<上と同じClient ID>
   X_CLIENT_SECRET=<XのClient Secret>
   ```

4. 起動する

   ```sh
   npm run web
   ```

## 外部サービス側の登録

リダイレクトURLは1文字でも違うとエラーになります。

- **X**（Developer Portal → User authentication settings → Callback URI）
  - `http://localhost:8081/oauth/x`（Web）
  - `skyshare://oauth/x`（アプリ）
- **Google**（Google Cloud Console → 認証情報 → ウェブ アプリケーションのクライアント）
  - 承認済みの JavaScript 生成元：`http://localhost:8081`
  - 承認済みのリダイレクト URI：`http://localhost:8081/oauth/google`

## ログインの流れ

- **X**：Authorization Code + PKCE。アプリは認可コードと `code_verifier`、`redirect_uri` を `POST /auth/oauth/x` に送り、交換はバックエンドが行います。
- **Google**：IDトークン（implicit）。Googleにはnonceのハッシュ値、バックエンドには元のnonceを送ります（`POST /auth/oauth/google`）。
- Webではログイン画面をポップアップで開きます。ポップアップがブロックされた場合はブラウザの設定で許可してください。
- アクセストークンはメモリだけに保持し、リフレッシュトークンを端末（ネイティブは SecureStore、Web は localStorage）に保存して起動時にセッションを復元します。

## 未対応

- アプリ（iOS / Android）版のGoogleログイン（`@react-native-google-signin/google-signin` などで別途対応予定）
- アプリ版のXログインは `skyshare://` スキームを使うため、Expo Go ではなく開発ビルド（`npx expo run:ios` など）が必要です
- `src/features/sky-capture/` の撮影機能はまだ画面に組み込んでいません

## コマンド

```sh
npm run web        # Webで起動
npm run typecheck  # 型チェック
```
