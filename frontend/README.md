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
   | `EXPO_PUBLIC_GOOGLE_IOS_CLIENT_ID` | Google Cloud の「iOS」OAuthクライアントID（iOSアプリ用） |
   | `EXPO_PUBLIC_X_CLIENT_ID` | X の OAuth 2.0 Client ID |

   `EXPO_PUBLIC_` の値はアプリに埋め込まれて誰でも見られます。X の Client Secret はここに書かず、バックエンドの `.env` だけに置いてください。

3. バックエンド（`backend/.env`）を合わせる

   ```sh
   CORS_ALLOWED_ORIGINS=http://localhost:8081
   GOOGLE_CLIENT_IDS=<WebクライアントID>,<iOSクライアントID>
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
- **Google（iOSアプリ）**（認証情報 → OAuthクライアントIDを作成 → iOS）
  - バンドルID：`com.shin31500929.skyshare`
  - リダイレクトURLの登録は不要です（クライアントIDを逆順にしたスキームに自動で戻ります）

## ログインの流れ

- **X**：Authorization Code + PKCE。アプリは認可コードと `code_verifier`、`redirect_uri` を `POST /auth/oauth/x` に送り、交換はバックエンドが行います。
- **Google**：WebはIDトークン（implicit）、iOSは Authorization Code + PKCE で受け取ったコードをアプリ内でIDトークンに交換します。どちらもGoogleにはnonceのハッシュ値、バックエンドには元のnonceを送ります（`POST /auth/oauth/google`）。
- Webではログイン画面をポップアップで開きます。ポップアップがブロックされた場合はブラウザの設定で許可してください。
- アクセストークンはメモリだけに保持し、リフレッシュトークンを端末（ネイティブは SecureStore、Web は localStorage）に保存して起動時にセッションを復元します。

## 空の写真を投稿する

- トップ画面（`src/app/index.tsx`）がみんなの新着投稿のタイムラインです。画面下の「空を投稿」から投稿画面（`src/app/post/new.tsx`）を開きます。
- Webではファイルを選び、アプリではカメラで撮影（ライブラリからも選択可）します。JPEG・PNG・WebP、10MBまで。
- 「位置情報を付ける」をONにすると現在地を付けて投稿します。正確な位置は自分にだけ表示されます。
- 画像はAPIから発行されたアップロード先へ直接送り、その後 `POST /posts` で投稿します（`src/features/posts/postsApi.ts`）。
- 自分の投稿は「削除」→「削除する」で消せます。
- アクセストークンが切れていたら自動で更新して再試行します（`AuthProvider` の `authorizedRequest`）。

## 未対応

- Android版のGoogleログイン（Googleがブラウザ方式を廃止しているため、`@react-native-google-signin/google-signin` などのネイティブSDKが必要。`app.json` の `android.package` も未設定）
- アプリ版のXログインは `skyshare://` スキームを使うため、Expo Go ではなく開発ビルド（`npx expo run:ios` など）が必要です
- `src/features/sky-capture/` の撮影機能（VisionCamera・色抽出）はまだ画面に組み込んでいません。今の投稿画面は `expo-image-picker` で撮影・選択します
- 時間枠（早朝・昼・夕方・夜）の判定と前後2時間の投稿制限、天気の付与

## コマンド

```sh
npm run web        # Webで起動
npm run typecheck  # 型チェック
```
