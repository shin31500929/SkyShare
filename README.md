# SkyShare

## Local backend setup

Start PostgreSQL from the repository root:

```sh
docker compose up -d db
```

From `backend`, run the API with the connection string matching the Compose credentials:

```sh
cd backend
DATABASE_URL='******localhost:5432/skyshare?sslmode=disable' go run ./cmd/api
```