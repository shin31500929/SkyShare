# SkyShare

## Local backend setup

Start PostgreSQL from the repository root:

```sh
docker compose up -d db
```

From `backend`, run the API with the connection string matching the Compose credentials:

```sh
cd backend
JWT_SECRET="$(openssl rand -hex 32)" \
  DATABASE_URL='******localhost:5432/skyshare?sslmode=disable' \
  go run ./cmd/api
```

`JWT_SECRET` must be at least 32 bytes. The command above generates a random secret for local development.
## Authentication

Users sign in with Google or X. The first login creates the user
(with a temporary username such as `user_3f9a1c0b7d2e`) and links the provider account.

| Method | Path | Auth | Description |
| --- | --- | --- | --- |
| POST | `/auth/oauth/google` | – | `{"id_token": "...", "nonce": "(optional)", "display_name": "(optional, first login)"}` |
| POST | `/auth/oauth/x` | – | `{"code": "...", "code_verifier": "...", "redirect_uri": "..."}` (Authorization Code + PKCE) |
| POST | `/auth/refresh` | – | `{"refresh_token": "..."}` → new token pair |
| POST | `/auth/logout` | – | `{"refresh_token": "..."}` |
| GET | `/auth/me` | Bearer | The signed-in user |
| PATCH | `/auth/me` | Bearer | Edit your profile: `{"username": "...", "display_name": "...", "bio": "..."}` (send only the fields to change) → updated user. Invalid value → 400, username taken (case-insensitive) → 409 |

Login responses look like:

```json
{"access_token": "...", "refresh_token": "...", "user": {"id": "...", "username": "..."}, "is_new_user": true}
```

When `nonce` is sent, the ID token's `nonce` claim must equal the hex-encoded SHA-256 of it
(pass the hashed value to the Google SDK and the raw value to the API).
Providers are enabled by setting `GOOGLE_CLIENT_IDS` and `X_CLIENT_ID` (+ `X_CLIENT_SECRET` for a confidential client)
(see `backend/.env.example`); unset providers return 404.

## Posts

Post images are not sent through the API. The app asks for an upload URL, `PUT`s the image there directly,
then creates the post with the returned `object_key`.

| Method | Path | Auth | Description |
| --- | --- | --- | --- |
| POST | `/uploads/presigned-url` | Bearer | `{"content_type": "image/jpeg", "size_bytes": 123456}` → `{"object_key", "upload_url", "method", "headers", "expires_at"}` (valid 10 min) |
| POST | `/posts` | Bearer | `{"image_key": "...", "caption": "(optional, ≤500)", "captured_at": "RFC3339", "latitude": 35.6, "longitude": 139.7}` |
| GET | `/posts?limit=20&cursor=...` | Bearer | All posts, newest first → `{"posts": [...], "next_cursor": "..." \| null}` |
| GET | `/posts?feed=following` | Bearer | Your own posts + posts of users you follow (same paging) |
| GET | `/posts/:id` | Bearer | One post |
| DELETE | `/posts/:id` | Bearer | Own post only (also deletes the image) |
| GET | `/users/:id/posts` | Bearer | One user's posts (same paging as `/posts`) |

Rules: JPEG / PNG / WebP up to 10MB; the upload URL only accepts the declared type and exact size;
`captured_at` must be within the last 24 hours; exact `location` is returned only to the post's author.

### Image storage

| `STORAGE_DRIVER` | Where images go |
| --- | --- |
| `local` (default) | `LOCAL_STORAGE_DIR` on the API server, served from `/uploads/local/...` (development) |
| `r2` | Cloudflare R2 (`R2_ACCOUNT_ID`, `R2_ACCESS_KEY_ID`, `R2_SECRET_ACCESS_KEY`, `R2_BUCKET`, optional `R2_PUBLIC_BASE_URL`) |

For R2 used from the web app, add a CORS rule to the bucket allowing `PUT` (and `GET`) with header `Content-Type`
from your web origin (e.g. `http://localhost:8081`).

Apply the new migration to existing databases:

```sh
psql "$DATABASE_URL" -f backend/migrations/000005_posts_image_key_unique.up.sql
```

## Follows

No new migration is needed (the `follows` table is in `000001_init`).

| Method | Path | Auth | Description |
| --- | --- | --- | --- |
| GET | `/users/:id/profile` | Bearer | User + `follower_count`, `following_count`, `is_me`, `is_following`, `is_followed_by` |
| PUT | `/users/:id/follow` | Bearer | Follow (idempotent) → updated profile. Following yourself → 400, unknown user → 404 |
| DELETE | `/users/:id/follow` | Bearer | Unfollow (idempotent) → updated profile |
| GET | `/users/:id/followers?limit=30&cursor=...` | Bearer | Followers, newest follow first → `{"users": [...], "next_cursor": "..." \| null}` |
| GET | `/users/:id/following?limit=30&cursor=...` | Bearer | Users they follow (same shape) |

Each user in the lists has `id`, `username`, `display_name`, `bio`, `avatar_key`, `followed_at`, `is_me`, `is_following` (whether *you* follow them).
