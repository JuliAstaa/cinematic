import adapter from '@sveltejs/adapter-static';
import { sveltekit } from '@sveltejs/kit/vite';
import tailwindcss from '@tailwindcss/vite';
import { defineConfig } from 'vite';

// The browser only ever talks to one address, so the session cookie stays first-party.
const api = 'http://127.0.0.1:8080';
const proxy = { '/api': api, '/assets': api };

export default defineConfig({
	plugins: [
		tailwindcss(),
		sveltekit({
			compilerOptions: {
				// Force runes mode for the project, except for libraries. Can be removed in svelte 6.
				runes: ({ filename }) =>
					filename.split(/[/\\]/).includes('node_modules') ? undefined : true
			},

			// The app is a private single-page client: every screen depends on the signed-in
			// account, so it builds to static files that any server (later, the Go one) can host.
			adapter: adapter({ fallback: '200.html' })
		})
	],
	server: { port: 5180, strictPort: true, proxy },
	preview: { port: 4180, strictPort: true, proxy }
});
