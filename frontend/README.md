# Cinémathèque client

SvelteKit 3, TypeScript and Tailwind CSS 4.

```sh
npm install
npm run dev       # http://localhost:5180, needs the API running
npm run check     # types
npm run build     # static files in build/
```

Copy `.env.example` to `.env` to point at another API. Imports from `src/lib` use the `#lib/` prefix and include the file extension, as SvelteKit 3 requires.
