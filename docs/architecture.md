# Architecture

## Backend

```
router → middleware → handler → service → repository (interfaces)
                                    │         ├── postgres
                                    │         └── mock + file (no database configured)
                                    └→ FileStore: MinIO (storage/), or none
```

- **handler** knows HTTP and nothing about storage.
- **service** holds the rules: validation, play counting, when a file is processed again.
- **repository** is a set of interfaces. `repository/mock` implements them, with all sample records in `seed.go` and `metadata.go`.
- **`cmd/server/main.go`** is the only place that chooses implementations.

### Data

- `cmd/server/main.go` uses PostgreSQL and MinIO when both are configured, and mock data when neither is.
- Schema changes go in a new numbered file in `repository/postgres/migrations`. Never edit one that has been released.
- `wikipedia/` implements `repository.Metadata`: summaries and posters from Wikipedia, people and dates from Wikidata. Browsers load posters straight from `upload.wikimedia.org`.
- `opensubtitles/` implements `repository.SubtitleSource` through Stremio's public add-ons, which need no account but are not guaranteed to stay. `subtitle/` reads SRT and VTT. Dialogue is kept in PostgreSQL as JSON, so it goes when the film does.
- An upload is streamed to MinIO under a new random key. Only then does the film switch to it and the old file get deleted, so a failed upload changes nothing. In the browser, `stores/uploads.svelte.ts` holds a queue for the whole app, so uploads carry on across pages until the tab is closed or reloaded. If a file cannot be deleted, the activity log says so.

## Frontend

```
routes → components → stores / player → services → api.ts → Go API
```

- `services/api.ts` is the only module that knows URLs, headers and the response envelope.
- `stores/resource.svelte.ts` gives every page the same loading, error and retry behaviour.
- `types/index.ts` mirrors `backend/internal/model`. Change them together.
- Design tokens are in `src/app.css`.
- The app builds to static files (`ssr = false`, fallback `200.html`), since every page depends on the current account.

### Player

`player/engine.ts` defines `PlaybackEngine`, which works in *film time*. `DirectPlayEngine` plays uploaded files as they are. Without storage, `DemoReelEngine` loops a 95-second reel for the film's full length, so seeking and resuming act as they will with real media. `player/controller.svelte.ts` holds state and saves progress; the Svelte components only draw controls. `PlayerHost` in the root layout keeps the player alive between pages, which is how the mini player goes on while browsing; `stores/cinema.svelte.ts` holds the film being shown. `player/preview.svelte.ts` reads the pictures shown over the timeline in the browser, through a second silent video on the same source.

## Path to production

| Next step | Where it goes | What stays the same |
| --- | --- | --- |
| **Resumable uploads** | `service/files.go`. An interrupted upload currently starts over | Media records |
| **Media details** | A worker that probes stored files and fills in resolution and codecs | Media pages |
| **Persistent sessions** | Move `service/sessions.go` behind a repository, so restarts do not sign people out | Cookie, login page |
| **HTTPS** | A domain or internal certificate in `frontend/Caddyfile`; containers are described in [deployment](deployment.md) | Everything else |

`player/subtitles.svelte.ts` loads and times subtitles. The demo reel also offers sample lines from `lib/mock/subtitles.ts`. The choice of audio track is only stored in the controller today.

### Quality

`original` is the stored file. For anything else, `ConvertedEngine` plays HLS (through hls.js, or natively on iPhones) from `internal/transcode`. The playlist lists the whole film in four-second pieces, but FFmpeg only makes those around the viewer: it runs about 48 seconds ahead, is suspended there, and starts again elsewhere after a jump. Pieces are deleted as the viewer moves on. A conversion ends after 90 seconds without requests, or after 15 if another viewer needs its place.
