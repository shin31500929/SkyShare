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

Users sign in with Google, Apple, or X. The first login creates the user
(with a temporary username such as `user_3f9a1c0b7d2e`) and links the provider account.

| Method | Path | Auth | Description |
| --- | --- | --- | --- |
| POST | `/auth/oauth/google` | – | `{"id_token": "...", "nonce": "(optional)"}` |
| POST | `/auth/oauth/apple` | – | `{"id_token": "...", "nonce": "(optional)", "display_name": "(optional, first login)"}` |
| POST | `/auth/oauth/x` | – | `{"code": "...", "code_verifier": "...", "redirect_uri": "..."}` (Authorization Code + PKCE) |
| POST | `/auth/refresh` | – | `{"refresh_token": "..."}` → new token pair |
| POST | `/auth/logout` | – | `{"refresh_token": "..."}` |
| GET | `/auth/me` | Bearer | The signed-in user |

Login responses look like:

```json
{"access_token": "...", "refresh_token": "...", "user": {"id": "...", "username": "..."}, "is_new_user": true}
```

When `nonce` is sent, the ID token's `nonce` claim must equal the hex-encoded SHA-256 of it
(pass the hashed value to the Google/Apple SDK and the raw value to the API).
Providers are enabled by setting `GOOGLE_CLIENT_IDS`, `APPLE_CLIENT_IDS`, and `X_CLIENT_ID`
(see `backend/.env.example`); unset providers return 404.
