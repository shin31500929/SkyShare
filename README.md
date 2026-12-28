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
| POST | `/posts` | Bearer | `{"image_key": "...", "caption": "(optional, ≤500)", "captured_at": "RFC3339", "latitude": 35.6, "longitude": 139.7, "time_zone": "Asia/Tokyo", "location_sharing": "approximate"}` |
| GET | `/posts?limit=20&cursor=...` | Bearer | All posts, newest first → `{"posts": [...], "next_cursor": "..." \| null}` |
| GET | `/posts?feed=following` | Bearer | Your own posts + posts of users you follow (same paging) |
| GET | `/posts/:id` | Bearer | One post |
| DELETE | `/posts/:id` | Bearer | Own post only (also deletes the image) |
| GET | `/users/:id/posts` | Bearer | One user's posts (same paging as `/posts`) |

Rules: JPEG / PNG / WebP up to 10MB; the upload URL only accepts the declared type and exact size;
`captured_at` must be within the last 24 hours; exact `location` is returned only to the post's author.

### Map (同じ空の下マップ)

| Method | Path | Auth | Description |
| --- | --- | --- | --- |
| GET | `/map/posts?min_lat=..&max_lat=..&min_lng=..&max_lng=..` | Bearer | Posts of the last 7 days inside the bounds, newest first (max 200) → `{"posts": [...]}`. `min_lng` > `max_lng` crosses the antimeridian |

`location_sharing` decides what others see as `map_location` (`{"latitude", "longitude", "approximate"}` or `null`):

- `private` (default when omitted, and for posts made before this feature): not on the map
- `approximate`: moved within 1 km. The same user posting from the same ~1 km cell always gets the same offset
  (derived from `JWT_SECRET`), so averaging many posts does not reveal the real place
- `exact`: the real location

For viewers other than the author, `sunrise_at` / `sunset_at` are cut to the minute, because the seconds would reveal the location.

Apply the new migration to existing databases:

```sh
psql "$DATABASE_URL" -f backend/migrations/000008_post_map_location.up.sql
```

### Sky colors, calendar and reactions

| Method | Path | Auth | Description |
| --- | --- | --- | --- |
| GET | `/users/:id/sky-days?from=2026-12-01&to=2026-12-31` | Bearer | The newest post per slot for each day that has posts (max 62 days) → `{"days": [{"date", "slots": [{"slot", "post_id", "image_url", "color"}]}]}` |
| PUT / DELETE | `/posts/:id/reactions/:kind` | Bearer | Add / remove a reaction: `beautiful`, `same_sky`, `healing` or `want_to_go` → `{"reactions": [{"kind", "count", "reacted"}]}` |

When a post is created, the API reads the uploaded image and stores one representative color as `sky_color` (`#RRGGBB`).
If that fails or takes more than 5 seconds, the post is still created and `sky_color` is `null`.

```sh
psql "$DATABASE_URL" -f backend/migrations/000010_sky_color_reactions_memories.up.sql
```

### Image storage

| `STORAGE_DRIVER` | Where images go |
| --- | --- |
| `local` (default) | `LOCAL_STORAGE_DIR` on the API server, served from `/uploads/local/...` (development) |
| `r2` | Cloudflare R2 (`R2_ACCOUNT_ID`, `R2_ACCESS_KEY_ID`, `R2_SECRET_ACCESS_KEY`, `R2_BUCKET`, optional `R2_PUBLIC_BASE_URL`) |

For R2 used from the web app, add a CORS rule to the bucket allowing `PUT` (and `GET`) with header `Content-Type`
from your web origin (e.g. `http://localhost:8081`).

Check the R2 settings in `backend/.env` against the real bucket (uploads, reads and deletes one test object):

```sh
cd backend && R2_LIVE_TEST=1 go test ./internal/storage -run TestR2Live -count=1 -v
```

Apply the new migration to existing databases:

```sh
psql "$DATABASE_URL" -f backend/migrations/000005_posts_image_key_unique.up.sql
```

### Time slots and weather

Every post gets a time slot, judged from `captured_at`, the location and the device's `time_zone` (IANA name, default `Asia/Tokyo`):

| Slot | When you can post |
| --- | --- |
| `morning` 早朝 | 15 minutes before/after sunrise at the photo's location |
| `day` 昼 | 2 hours from a random time between 7:00 and 16:00 (local time) |
| `evening` 夕方 | 15 minutes before/after sunset |
| `night` 夜 | 2 hours from a random time between 20:00 and 3:00 |

- The random times are the same for everyone on a given date and are derived from `TIME_SLOT_SECRET`
  (falls back to a key derived from `JWT_SECRET`). They are not revealed before they start.
- Sunrise/sunset windows win when they overlap with day/night. Without a location only day/night are available.
- Sunrise and sunset are computed on the server (no API). A photo outside every slot, or a post sent more than
  30 minutes after its slot ended, is rejected with `422 {"code": "outside_time_slot"}`.
- Weather (WMO code, temperature, cloud cover) comes from [Open-Meteo](https://open-meteo.com/) (no API key; the free tier is for non-commercial use).
  It is best-effort: if it fails, the post is created without weather. `WEATHER_PROVIDER=off` disables it.

Posts now include `time_slot`, `slot_date`, `time_zone`, `sunrise_at`, `sunset_at` and `weather` (`{"code", "temperature_c", "cloud_cover"}` or `null`).

| Method | Path | Auth | Description |
| --- | --- | --- | --- |
| GET | `/time-slots/current?latitude=..&longitude=..&time_zone=Asia/Tokyo` | Bearer | `{"current": {slot, date, starts_at, ends_at} \| null, "next": {...}, "sunrise_at", "sunset_at"}`. For day/night not started yet, `starts_at`/`ends_at` are `null` |
| GET | `/settings/notifications` | Bearer | `{"time_slots": true, "osusowake": true, "memories": true, "quiet_hours": true}` (default on) |
| PATCH | `/settings/notifications` | Bearer | Send only the fields to change, e.g. `{"osusowake": false}` |

### Push notifications

The API server checks every minute whether a time slot has just started for each registered device, and sends a push
through the [Expo Push API](https://docs.expo.dev/push-notifications/sending-notifications/):
sunrise/sunset 15 minutes before, day/night at their random time. Each user gets one notification per slot and date
(recorded in `notification_deliveries`, so several API servers do not double-send). Users who turned `time_slots` off
get nothing. Tokens that Expo reports as `DeviceNotRegistered` are deleted.

**Osusowake (空のおすそわけ):** when someone posts, up to 3 random mutual followers (both follow each other, `osusowake` on,
device registered) get a push. Only the author's first post in a time slot triggers it.
Users with `quiet_hours` on are skipped from 23:00 to 7:00 in their own time zone.

**Memories (1年前の空):** at 8:00 local time, users with `memories` on who posted on the same date last year get a push that
opens that day in the calendar.

```sh
psql "$DATABASE_URL" -f backend/migrations/000009_osusowake_notifications.up.sql
```

| Method | Path | Auth | Description |
| --- | --- | --- | --- |
| PUT | `/devices/push-token` | Bearer | `{"token": "ExponentPushToken[...]", "platform": "ios" \| "android", "time_zone": "Asia/Tokyo", "latitude": 35.68, "longitude": 139.77}` → 204. Location is optional and stored rounded to 2 decimals (~1 km) |
| DELETE | `/devices/push-token` | Bearer | `{"token": "..."}` → 204 (on logout) |

Env: `PUSH_NOTIFICATIONS=off` disables sending, `EXPO_ACCESS_TOKEN` is needed only if "Enhanced push security" is on in Expo.

The app side needs an EAS project ID (`npx eas-cli init` writes it to `app.json`) and a development or production build
(push notifications do not work on the web, and not in Expo Go on Android).

Apply the new migration to existing databases:

```sh
psql "$DATABASE_URL" -f backend/migrations/000007_push_devices.up.sql
```

Apply the new migration to existing databases:

```sh
psql "$DATABASE_URL" -f backend/migrations/000006_post_time_slot_weather.up.sql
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
| GET | `/search/users?q=...&limit=20` | Bearer | Search users by username or display name (case-insensitive substring; a leading `@` is ignored; `q` ≤ 50 chars; `limit` ≤ 50) → `{"users": [{id, username, display_name, bio, avatar_key, is_me, is_following, is_followed_by}]}`. Order: exact username → username prefix → display name prefix → others, then by follower count |

Each user in the lists has `id`, `username`, `display_name`, `bio`, `avatar_key`, `followed_at`, `is_me`, `is_following` (whether *you* follow them).
