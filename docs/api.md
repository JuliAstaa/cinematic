# API reference

Base URL: `http://127.0.0.1:8080/api/v1`

## Conventions

Success: `{"data": …}`. Lists of movies add `"meta": {"total": 18, "years": [2000, 1984, …]}`, where `total` counts matches before `limit`. Deletions return `204` with no body.

Failure:

```json
{
  "error": {
    "code": "validation_failed",
    "message": "Some details need attention.",
    "fields": { "title": "Enter the film's title.", "media.format": "Choose MKV or MP4." }
  }
}
```

| Status | Code | Meaning |
| --- | --- | --- |
| 400 | `bad_request` | Malformed JSON, unknown field, wrong content type or bad query value |
| 401 | `signed_out` | No valid session |
| 401 | `bad_credentials` | Wrong username or password |
| 403 | `cross_origin` | A change requested by another website |
| 403 | `forbidden` | The account is not an admin |
| 404 | `not_found` | No such record or address |
| 405 | `method_not_allowed` | See the `Allow` header |
| 409 | `conflict` | Already on the watchlist |
| 409 | `media_not_ready` | The file is queued, processing or failed |
| 409 | `protected_account` | Admin accounts cannot be deleted |
| 422 | `validation_failed` | See `fields` |
| 429 | `too_many_attempts` | Eight failed sign-ins within 15 minutes |
| 500 | `internal_error` | Unexpected; details are only in the server log |

Request bodies must be `application/json`, up to 1 MiB.

With storage configured, the `media` part of a movie body is ignored; files are sent to the `/file` endpoint. `GET /movies/{id}/stream` serves the stored file with byte ranges.

## Signing in

Everything except `/health` and signing in needs a session, including `/assets`. The session is an `HttpOnly`, `SameSite=Strict` cookie lasting 30 days. Sessions are kept in memory, so an API restart signs everyone out.

| Endpoint | Body | Notes |
| --- | --- | --- |
| `POST /auth/login` | `{"username": "…", "password": "…"}` | Returns the user and sets the cookie |
| `POST /auth/logout` | | |
| `GET /auth/me` | | The signed-in user |
| `PUT /auth/password` | `{"currentPassword": "…", "newPassword": "…"}` | Signs out every other device |

## Catalogue

| Endpoint | Returns |
| --- | --- |
| `GET /health` | Status; needs no session |
| `GET /movies` | Movies. Query: `q` (title, original title, director, cast), `genre`, `year`, `sort` (`added`, `title`, `year`, `popular`), `limit`, `offset` |
| `GET /movies/featured` | The featured movie, or the best rated if none is marked |
| `GET /movies/{id}` | A movie with its `media` |
| `GET /movies/{id}/playback` | Stream source, duration, resume position and tracks |
| `GET /movies/{id}/subtitles/{subtitle}` | The dialogue: `[{"start": 1.0, "end": 2.5, "text": "Halo"}]`, in seconds |
| `GET /genres` | `[{"name": "Drama", "count": 10}]` |
| `GET /users` | Accounts; admin only, same as `/admin/users` |

`source.type` in the playback reply is `direct`, or `demo` with mock data.

When FFmpeg is installed, `source.convertedUrl` is set and `qualities` lists `original` and presets such as `720-4000` (picture height, then the most kilobits per second). `GET {convertedUrl}/{player}/{quality}/index.m3u8` is an HLS playlist of that version; any height from 240 to 2160 and rate from 200 to 40000 is accepted. `player` is any ID the player makes up; each has one conversion at a time, which `DELETE {convertedUrl}/{player}` ends early. `503 converter_busy` means the server's limit is reached.

## Per account

| Endpoint | Body | Notes |
| --- | --- | --- |
| `GET /watchlist` | | Newest first, each with its `movie` |
| `POST /watchlist` | `{"movieId": "stalker-1979"}` | `201`, or `409` if already saved |
| `DELETE /watchlist/{movieId}` | | |
| `GET /progress` | | Newest first, each with its `movie` and `completed` (95% or more) |
| `PUT /progress/{movieId}` | `{"currentPosition": 620, "duration": 9180}` | Seconds. A first viewing also counts as a play |
| `DELETE /progress/{movieId}` | | |

## Admin only

| Endpoint | Notes |
| --- | --- |
| `GET /admin/dashboard` | Totals, storage, media status counts, recent movies and activity |
| `GET /admin/movies` | Same query as `/movies`; includes `media` |
| `POST /admin/movies` | `201` with a `Location` header |
| `PUT /admin/movies/{id}` | Replaces all fields. A new file name or format is queued again |
| `DELETE /admin/movies/{id}` | Also removes its media record, watchlist entries and progress |
| `GET /admin/media` | Every media file |
| `GET /admin/capabilities` | `{"uploads": true, "lookup": true}`: whether files and film lookup are real |
| `PUT /admin/movies/{id}/file?filename=` | The raw MKV or MP4 file as the body, with `Content-Length`. Replaces any earlier file. `501 no_storage` with mock data |
| `GET /admin/movies/{id}/subtitles` | The film's subtitles |
| `POST /admin/movies/{id}/subtitles?filename=&language=` | The raw SRT or VTT file as the body, up to 5 MB. `language` is a code such as `id` |
| `GET /admin/movies/{id}/subtitles/search?imdb=` | OpenSubtitles results, best guesses first. `imdb` is an optional IMDb link; otherwise title and year are used, and `film` is null when they match nothing. `502` when the service fails, `501` with mock data |
| `POST /admin/movies/{id}/subtitles/online` | `{"imdbId", "id"}` from the search. `409` if already added |
| `DELETE /admin/movies/{id}/subtitles/{subtitle}` | |
| `GET /admin/users` | Accounts, without passwords |
| `POST /admin/users` | `{"username", "name", "email", "password"}`. Always creates a viewer; name and email are optional |
| `PUT /admin/users/{id}/password` | `{"password"}`. Signs that user out |
| `DELETE /admin/users/{id}` | Also removes their list and progress |
| `GET /admin/metadata/search?q=` | Up to six films from Wikipedia, best match first; a year at the end of `q` favours that year. `502` when Wikipedia fails. With mock data, eight sample results |

Movie body for `POST` and `PUT`:

```json
{
  "title": "Rashomon",
  "originalTitle": "羅生門",
  "overview": "Four witnesses, no two accounts alike.",
  "releaseYear": 1950,
  "runtime": 88,
  "genres": ["Crime", "Drama"],
  "director": "Akira Kurosawa",
  "cast": ["Toshirō Mifune", "Machiko Kyō"],
  "rating": 8.2,
  "posterUrl": "",
  "backdropUrl": "",
  "featured": false,
  "media": { "filename": "rashomon-1950.mkv", "format": "MKV", "fileSize": 21000000000 }
}
```

`runtime` is in minutes and `fileSize` in bytes. `originalTitle`, `cast`, `rating` and the artwork URLs are optional. Only one movie is featured at a time.

## Static files

`/assets/posters/…`, `/assets/backdrops/…` and `/assets/reel/demo-reel.mp4` are served from the API root, outside `/api/v1`, with byte-range support.
