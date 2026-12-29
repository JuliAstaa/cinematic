# Cinémathèque

**The Vintage Film Archive.** A self-hosted library for watching and managing your own films, styled after 1980s and 1990s film magazines.

A SvelteKit client and a Go REST API, with films and accounts in PostgreSQL and film files in MinIO. Without those two it runs on built-in **mock data**, which is the quickest way to try it. Film details and posters are looked up on Wikipedia, without an account or key. Films play as uploaded, or in a smaller quality that FFmpeg makes while they are being watched. The second also plays files the browser does not support itself.

## Run it

You need Go 1.26+ and Node 24+. Use two terminals:

```sh
cd backend
CINEMATHEQUE_ADMIN_PASSWORD='choose-one' go run ./cmd/server   # http://127.0.0.1:8080
```

```sh
cd frontend
npm install
npm run dev                  # http://localhost:5180
```

Open http://localhost:5180 and sign in as `herbst`. The password variable is only needed the first time; without it, one is generated and printed in the log.

With mock data, accounts are kept in `backend/data/users.json`. Everything else lives in memory and resets when the API restarts.

## What to try with mock data

- Resume *Vertigo* or *Seven Samurai* from **Continue watching**, or save films to **My List**.
- Create a viewer under **Admin → Users**, then sign in as them: they get their own list and no admin pages.
- In **Admin → Add movie**, look up "Kurosawa", choose a result, give it a file name and size, and save. In **Media**, its file moves from queued to processing to ready in about 20 seconds.
- *Modern Times* (processing) and *Nosferatu* (failed) show what a film looks like when it cannot be played.

Player keys: `Space`/`K` play, `←`/`→` 10 seconds, `↑`/`↓` volume, `M` mute, `C` subtitles, `F` full screen, `Esc` mini player.

## Check it

```sh
cd backend  && go vet ./... && go test -race ./...
cd frontend && npm run check && npm run build
```

The API tests use mock data. To run the same tests on PostgreSQL, set `CINEMATHEQUE_TEST_DATABASE_URL` to a scratch database; each test makes and drops its own schema.

`npm run preview` serves the production build on http://localhost:4180.

## Configuration

| Variable | Used by | Default |
| --- | --- | --- |
| `CINEMATHEQUE_ADDR` | API | `127.0.0.1:8080` |
| `CINEMATHEQUE_ADMIN_USERNAME` | API, first start | `herbst` |
| `CINEMATHEQUE_ADMIN_PASSWORD` | API, first start | Generated and logged |
| `CINEMATHEQUE_DATA_DIR` | API | `data` |
| `CINEMATHEQUE_DB_HOST`, `_PORT`, `_NAME`, `_USER`, `_PASSWORD`, `_SSLMODE` | API | No host: mock data. Port `5432`, name `cinematic`, SSL `prefer` |
| `CINEMATHEQUE_S3_ENDPOINT`, `_BUCKET`, `_ACCESS_KEY`, `_SECRET_KEY`, `_TLS` | API; set together with the database | Bucket `cinematic`, TLS `false` |
| `CINEMATHEQUE_SAMPLE_DATA` | API; `true` fills an empty database with sample films | `false` |
| `CINEMATHEQUE_SECURE_COOKIES` | API; set `true` behind HTTPS | `false` |
| `CINEMATHEQUE_TRUST_PROXY` | API; read client addresses from `CF-Connecting-IP` (Cloudflare Tunnel) or `X-Forwarded-For` | `false` |
| `CINEMATHEQUE_CONVERT_LIMIT` | API; films converted to a smaller quality at once. `0` turns it off. Needs FFmpeg | `2` |
| `CINEMATHEQUE_CONVERT_DIR` | API; holds the pieces being watched | System temp folder |
| `CINEMATHEQUE_ALLOWED_ORIGINS` | API; other sites allowed to call it | ports 5180 and 4180 on `localhost` and `127.0.0.1` |
| `VITE_API_URL` | Client, at build time | Empty: the same address as the site |

In development, Vite forwards `/api` and `/assets` to the API, so the browser sees one address.

## Layout

```
backend/        Go API
frontend/       SvelteKit client
tools/artwork/  Generator for the poster, backdrop and demo reel artwork
docs/           API reference and architecture
```

- [API reference](docs/api.md)
- [Architecture and the path to production](docs/architecture.md)
- [Deploying with Docker](docs/deployment.md)

The sample films and credits are real; their files, ratings and play counts are not. Every sample poster and backdrop, and the demo reel, was drawn for this project.
