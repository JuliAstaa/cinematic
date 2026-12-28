# Artwork generator

Draws every poster and backdrop from code, then builds the demo reel. The output is committed in `backend/internal/assets`, so this is only needed to change the art.

```sh
npm install
npm run generate              # all films, or: npm run generate vertigo
npm run reel                  # needs ffmpeg
```

It uses an installed Chrome or Chromium; set `CHROME_PATH` if it is not found. `scenes.mjs` has one entry per film.
