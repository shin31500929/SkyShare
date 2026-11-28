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