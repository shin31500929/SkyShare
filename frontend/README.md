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
- 起動時にサーバーへつながらないときは、保存済みのログインを消さずに接続できない旨を表示し、5秒ごとに自動でつなぎ直します。
- アクセストークンはメモリだけに保持し、リフレッシュトークンを端末（ネイティブは SecureStore、Web は localStorage）に保存して起動時にセッションを復元します。

## 空の写真を投稿する

- トップ画面（`src/app/index.tsx`）がみんなの新着投稿のタイムラインです。画面下の「空を投稿」から投稿画面（`src/app/post/new.tsx`）を開きます。
- Webではファイルを選び、アプリではカメラで撮影（ライブラリからも選択可）します。JPEG・PNG・WebP、10MBまで。
- 「位置情報を付ける」をONにすると現在地を付けて投稿します。「地図での公開」で、だいたい（約1km以内でずらす・初期値）／正確／出さない を選べます。
- 画像はAPIから発行されたアップロード先へ直接送り、その後 `POST /posts` で投稿します（`src/features/posts/postsApi.ts`）。
- 自分の投稿は「削除」→「削除する」で消せます。
- アクセストークンが切れていたら自動で更新して再試行します（`AuthProvider` の `authorizedRequest`）。

## 同じ空の下マップ

- トップ画面のピンのアイコンから開きます（`src/app/map.tsx`、`src/features/map/`）。最近1週間の投稿を、表示している範囲だけ読み込みます。
- iOSは `react-native-maps`（Apple マップ・APIキー不要）です。ネイティブのライブラリなので、追加後に一度 `npx expo run:ios` でビルドし直してください。
- WebとAndroidでは地図の代わりに写真の一覧を表示します。

## 1日の空・空カレンダー・リアクション（`src/features/skyDays/`）

- プロフィールの「今日の空」に、早朝・昼・夕方・夜の4分割グリッドを表示します。4枠そろうと、写真から取り出した色のパレットが付きます。
- 「空カレンダー」（`src/app/users/[id]/calendar.tsx`）は1か月分の空の色です。日付を選ぶとその日のグリッドを表示します。
- 1年前の同じ日に投稿があれば、トップ画面に「1年前の空」を表示します（朝8時の通知は設定でオフにできます）。
- 投稿には4種類のリアクション（きれい・同じ空！・癒された・行ってみたい）を付けられます。

## 未対応

- Androidの地図（Google Maps のAPIキーが必要。用意したら `SkyMap.ios.tsx` を共通にする）

- Android版のGoogleログイン（Googleがブラウザ方式を廃止しているため、`@react-native-google-signin/google-signin` などのネイティブSDKが必要。`app.json` の `android.package` も未設定）
- アプリ版のXログインは `skyshare://` スキームを使うため、Expo Go ではなく開発ビルド（`npx expo run:ios` など）が必要です
- `src/features/sky-capture/` の撮影機能（VisionCamera）はまだ画面に組み込んでいません。今の投稿画面は `expo-image-picker` で撮影・選択します

## コマンド

```sh
npm run web        # Webで起動
npm run typecheck  # 型チェック
```
