<script lang="ts">
	import Upload from '@lucide/svelte/icons/upload';
	import { onDestroy, tick, untrack } from 'svelte';
	import { beforeNavigate } from '$app/navigation';
	import Backdrop from '#lib/components/movie/Backdrop.svelte';
	import Poster from '#lib/components/movie/Poster.svelte';
	import Button from '#lib/components/ui/Button.svelte';
	import { toApiError } from '#lib/services/api.ts';
	import type { MediaFormat, MetadataResult, MovieDetail, MovieInput } from '#lib/types/index.ts';
	import FormField from '#lib/components/ui/FormField.svelte';
	import ProgressRule from '#lib/components/ui/ProgressRule.svelte';
	import { fileProblem, formatOf, minutesOf, uploadFile } from '#lib/services/upload.ts';
	import { titleFromFilename } from '#lib/utils/filename.ts';
	import { fileSize } from '#lib/utils/format.ts';
	import MetadataLookup from './MetadataLookup.svelte';

	let { movie, uploads, lookup: realLookup = false, submitText, onsave }: {
		movie?: MovieDetail;
		/** Whether the server stores real files. */
		uploads: boolean;
		/** Whether the server can look films up. */
		lookup?: boolean;
		submitText: string;
		onsave: (input: MovieInput, upload?: (movieId: string) => Promise<unknown>) => Promise<void>;
	} = $props();

	const GENRES = ['Action', 'Adventure', 'Comedy', 'Crime', 'Documentary', 'Drama', 'Family', 'Fantasy', 'Horror', 'Musical', 'Mystery', 'Romance', 'Science Fiction', 'Thriller', 'Western'];

	// The form edits its own copy, so nothing changes until it is saved.
	let form = $state(
		untrack(() => ({
			title: movie?.title ?? '',
			originalTitle: movie?.originalTitle ?? '',
			overview: movie?.overview ?? '',
			releaseYear: movie?.releaseYear ?? (null as number | null),
			runtime: movie?.runtime ?? (null as number | null),
			genres: [...(movie?.genres ?? [])],
			director: movie?.director ?? '',
			cast: movie?.cast.join(', ') ?? '',
			rating: movie?.rating ?? (null as number | null),
			posterUrl: movie?.posterUrl ?? '',
			backdropUrl: movie?.backdropUrl ?? '',
			featured: movie?.featured ?? false,
			filename: movie?.media?.filename ?? '',
			format: (movie?.media?.format ?? 'MKV') as MediaFormat,
			gigabytes: movie?.media ? movie.media.fileSize / 1e9 : (null as number | null)
		}))
	);
	let errors = $state.raw<Record<string, string>>({});
	let problem = $state('');
	let saving = $state(false);
	let file = $state.raw<File>();
	let length = $state.raw<number | null>(null); // minutes, read from the chosen file
	let sent = $state<number>(); // 0 to 1 while a file is uploading
	let finder = $state<MetadataLookup>();
	// A new film starts from its file, whose name usually says which film it is.
	const fileFirst = $derived(uploads && realLookup && !movie);
	const leaving = new AbortController();
	onDestroy(() => leaving.abort());
	beforeNavigate((to) => {
		if (sent === undefined) return;
		// Closing the tab shows the browser's own question instead.
		if (to.type === 'leave' || !confirm('The film is still uploading. Leave and cancel the upload?')) to.cancel();
	});
	let element: HTMLFormElement;
	const genres = $derived([...new Set([...GENRES, ...form.genres])]);

	function fill(r: MetadataResult) {
		Object.assign(form, {
			title: r.title, originalTitle: r.originalTitle, overview: r.overview, releaseYear: r.releaseYear || null, runtime: r.runtime || length, genres: [...r.genres],
			director: r.director, cast: r.cast.join(', '), rating: r.rating || null, posterUrl: r.posterUrl, backdropUrl: r.backdropUrl
		});
		errors = {};
	}

	async function choose(chosen: File | undefined) {
		if (!chosen) return;
		if (uploads) {
			const wrong = await fileProblem(chosen);
			errors = { ...errors, 'media.filename': wrong };
			file = wrong ? undefined : chosen;
			length = file ? await minutesOf(file) : null;
			form.runtime ||= length;
			// Never replace something already typed or chosen.
			if (file && fileFirst && !form.title.trim()) {
				const best = await finder?.match(titleFromFilename(chosen.name));
				if (best && !form.title.trim()) fill(best);
			}
			return;
		}
		// Simulated files: only the name and size are read.
		form.filename = chosen.name;
		form.gigabytes = Math.max(0.001, Number((chosen.size / 1e9).toFixed(3)));
		form.format = formatOf(chosen.name) ?? form.format;
	}

	async function upload(movieId: string) {
		if (!file) return;
		sent = 0;
		try {
			await uploadFile(movieId, file, (part) => (sent = part), leaving.signal);
		} finally {
			sent = undefined;
		}
	}

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		saving = true;
		problem = '';
		errors = {};
		try {
			await onsave({
				title: form.title, originalTitle: form.originalTitle, overview: form.overview, director: form.director,
				// The year is a whole number; the server explains anything out of range.
				releaseYear: Math.trunc(form.releaseYear ?? 0), runtime: Math.trunc(form.runtime ?? 0), rating: form.rating ?? 0,
				genres: form.genres, cast: form.cast.split(','), posterUrl: form.posterUrl, backdropUrl: form.backdropUrl, featured: form.featured,
				media: { filename: form.filename, format: form.format, fileSize: Math.round((form.gigabytes ?? 0) * 1e9) }
			}, file && upload);
		} catch (e) {
			const error = toApiError(e);
			errors = error.fields;
			problem = error.message;
			await tick();
			(element.querySelector<HTMLElement>('[aria-invalid="true"]') ?? element.querySelector<HTMLElement>('[role="alert"]'))?.focus();
		}
		saving = false;
	}
</script>

{#snippet media()}
		<fieldset class="grid gap-5 sm:grid-cols-4">
			<legend class="mb-4 font-display text-2xl font-bold">Media file</legend>
			<label class="flex min-h-24 cursor-pointer flex-col items-center justify-center gap-1 border border-dashed border-ink/60 bg-ivory/60 p-4 text-center transition-colors hover:bg-ivory has-focus-visible:outline-2 has-focus-visible:outline-burgundy sm:col-span-4">
				<span class="flex items-center gap-2 font-medium"><Upload size={18} aria-hidden="true" /> Choose an MKV or MP4 file</span>
				<span class="text-sm text-ink-soft [overflow-wrap:anywhere]">
					{#if !uploads}Simulated upload: only the name and size are read. You can also type them below.
					{:else if file}{file.name}, {fileSize(file.size)}. Uploads when you save.
					{:else if movie?.media?.storagePath}Now: {movie.media.filename}, {fileSize(movie.media.fileSize)}. A new file replaces it.
					{:else}Optional; you can add the file later. MP4 with H.264 and AAC plays in every browser.{/if}
				</span>
				<input type="file" accept=".mkv,.mp4" class="sr-only" disabled={saving} aria-invalid={uploads && errors['media.filename'] ? 'true' : undefined} onchange={(e) => choose(e.currentTarget.files?.[0])} />
			</label>
			{#if uploads}
				{#if errors['media.filename']}<p role="alert" class="text-sm font-medium text-burgundy-deep sm:col-span-4">{errors['media.filename']}</p>{/if}
			{:else}
			<FormField label="File name" error={errors['media.filename']} class="sm:col-span-2">{#snippet control(a)}<input {...a} class="field" placeholder="rashomon-1950.mkv" bind:value={form.filename} />{/snippet}</FormField>
			<FormField label="Format" error={errors['media.format']}>{#snippet control(a)}<select {...a} class="field" bind:value={form.format}><option>MKV</option><option>MP4</option></select>{/snippet}</FormField>
			<FormField label="File size (GB)" error={errors['media.fileSize']}>{#snippet control(a)}<input {...a} class="field" type="number" inputmode="decimal" step="any" bind:value={form.gigabytes} />{/snippet}</FormField>
			{/if}
		</fieldset>
{/snippet}

{#if !movie}<div class="mb-10"><MetadataLookup bind:this={finder} real={realLookup} onselect={(r) => { fill(r); element.scrollIntoView({ block: 'start' }); }} /></div>{/if}

<form bind:this={element} onsubmit={submit} novalidate class="grid scroll-mt-6 gap-x-12 gap-y-10 xl:grid-cols-[minmax(0,1fr)_16rem]">
	<div class="grid gap-y-10">
		{#if fileFirst}{@render media()}{/if}
		<fieldset class="grid gap-x-5 gap-y-5 sm:grid-cols-6">
			<legend class="mb-4 font-display text-2xl font-bold">Movie details</legend>
			<FormField label="Movie title" error={errors.title} class="sm:col-span-3">{#snippet control(a)}<input {...a} class="field" bind:value={form.title} />{/snippet}</FormField>
			<FormField label="Original title" error={errors.originalTitle} hint="Leave empty if it is the same." class="sm:col-span-3">{#snippet control(a)}<input {...a} class="field" bind:value={form.originalTitle} />{/snippet}</FormField>
			<FormField label="Release year" error={errors.releaseYear} class="sm:col-span-2">{#snippet control(a)}<input {...a} class="field" type="number" inputmode="numeric" bind:value={form.releaseYear} />{/snippet}</FormField>
			<FormField label="Runtime (minutes)" error={errors.runtime} class="sm:col-span-2">{#snippet control(a)}<input {...a} class="field" type="number" inputmode="numeric" bind:value={form.runtime} />{/snippet}</FormField>
			<FormField label="Rating (0 to 10)" error={errors.rating} class="sm:col-span-2">{#snippet control(a)}<input {...a} class="field" type="number" inputmode="decimal" step="0.1" bind:value={form.rating} />{/snippet}</FormField>
			<FormField label="Overview" error={errors.overview} class="sm:col-span-6">{#snippet control(a)}<textarea {...a} class="field font-serif text-[0.95rem] leading-relaxed" rows="5" bind:value={form.overview}></textarea>{/snippet}</FormField>
			<FormField label="Director" error={errors.director} class="sm:col-span-2">{#snippet control(a)}<input {...a} class="field" bind:value={form.director} />{/snippet}</FormField>
			<FormField label="Cast" error={errors.cast} hint="Separate names with commas." class="sm:col-span-4">{#snippet control(a)}<input {...a} class="field" bind:value={form.cast} />{/snippet}</FormField>
			<div class="sm:col-span-6" role="group" aria-labelledby="genres-label" aria-describedby={errors.genres ? 'genres-error' : undefined}>
				<p id="genres-label" class="mb-2 text-sm font-medium">Genre</p>
				<div class="flex flex-wrap gap-2">
					{#each genres as genre (genre)}
						<label class="flex h-10 cursor-pointer items-center border border-ink/50 px-3 text-sm transition-colors hover:border-ink has-checked:border-ink has-checked:bg-ink has-checked:text-ivory has-focus-visible:outline-2 has-focus-visible:outline-offset-2 has-focus-visible:outline-burgundy">
							<input type="checkbox" class="sr-only" value={genre} bind:group={form.genres} aria-invalid={errors.genres ? 'true' : undefined} />{genre}
						</label>
					{/each}
				</div>
				{#if errors.genres}<p id="genres-error" class="mt-1 text-sm font-medium text-burgundy-deep">{errors.genres}</p>{/if}
			</div>
		</fieldset>

		<fieldset class="grid gap-5 sm:grid-cols-2">
			<legend class="mb-4 font-display text-2xl font-bold">Artwork</legend>
			<FormField label="Poster URL" error={errors.posterUrl} hint="Without one, the title is typeset as a poster.">{#snippet control(a)}<input {...a} class="field" inputmode="url" bind:value={form.posterUrl} />{/snippet}</FormField>
			<FormField label="Backdrop URL" error={errors.backdropUrl}>{#snippet control(a)}<input {...a} class="field" inputmode="url" bind:value={form.backdropUrl} />{/snippet}</FormField>
		</fieldset>

		{#if !fileFirst}{@render media()}{/if}

		<label class="flex cursor-pointer items-center gap-3"><input type="checkbox" class="size-5 accent-burgundy" bind:checked={form.featured} /> Feature this movie on the front page</label>

		<div class="border-t border-ink pt-5">
			{#if problem}<p role="alert" tabindex="-1" class="mb-4 font-medium text-burgundy-deep">{problem}</p>{/if}
			{#if sent !== undefined}
				<div class="mb-5">
					<ProgressRule value={sent} max={1} label="Upload progress" />
					<p class="numerals mt-2 text-sm">{sent < 1 ? `Uploading, ${Math.floor(sent * 100)}%. Keep this page open.` : 'Finishing: the server is storing the file.'}</p>
				</div>
			{/if}
			<div class="flex flex-wrap gap-3">
				<Button type="submit" disabled={saving}>{saving ? 'Saving…' : submitText}</Button>
				<Button variant="outline" href="/admin/movies">Cancel</Button>
			</div>
		</div>
	</div>

	<aside class="hidden xl:block" aria-hidden="true">
		<div class="sticky top-8">
			<p class="mb-2 text-sm font-medium">Preview</p>
			<Poster movie={{ title: form.title || 'Untitled', releaseYear: form.releaseYear ?? 0, posterUrl: form.posterUrl }} />
			<Backdrop movie={form} class="mt-4 aspect-video" />
		</div>
	</aside>
</form>
