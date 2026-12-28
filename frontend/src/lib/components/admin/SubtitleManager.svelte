<script lang="ts">
	import Search from '@lucide/svelte/icons/search';
	import Upload from '@lucide/svelte/icons/upload';
	import Button from '#lib/components/ui/Button.svelte';
	import FormField from '#lib/components/ui/FormField.svelte';
	import LoadError from '#lib/components/ui/LoadError.svelte';
	import { toApiError } from '#lib/services/api.ts';
	import { fetchSubtitle, findSubtitles, listSubtitles, removeSubtitle, uploadSubtitle } from '#lib/services/subtitles.ts';
	import { resource } from '#lib/stores/resource.svelte.ts';
	import type { SubtitleSearch } from '#lib/types/index.ts';

	let { movieId, online }: { movieId: string; /** Whether the server can search the internet. */ online: boolean } = $props();

	const LANGUAGES = ['id', 'en', 'ms', 'jv', 'su', 'ar', 'zh', 'zh-Hant', 'nl', 'fil', 'fr', 'de', 'hi', 'it', 'ja', 'ko', 'pt', 'ru', 'es', 'ta', 'th', 'tr', 'vi'];
	const names = new Intl.DisplayNames(['en'], { type: 'language' });

	const have = resource(() => listSubtitles(movieId));
	let language = $state('id'); // of the file to upload
	let wanted = $state('id'); // of the search results
	let imdb = $state('');
	let found = $state.raw<SubtitleSearch>();
	let busy = $state(''); // what is under way: 'upload', 'search' or a subtitle's ID
	let errors = $state.raw<{ upload?: string; search?: string; list?: string }>({});

	const languages = $derived([...new Map(found?.results.map((r) => [r.language, r.label])).entries()].sort((a, b) => a[1].localeCompare(b[1])));
	const shown = $derived(found?.results.filter((r) => r.language === wanted) ?? []);
	const added = $derived(new Set(have.data?.map((s) => s.onlineId)));

	async function run(name: string, place: 'upload' | 'search' | 'list', work: () => Promise<unknown>) {
		if (busy) return;
		busy = name;
		errors = {};
		try {
			await work();
		} catch (e) {
			const error = toApiError(e);
			errors = { [place]: Object.values(error.fields)[0] ?? error.message };
		}
		busy = '';
	}
	const reload = async () => (have.data = await listSubtitles(movieId));

	const upload = (input: HTMLInputElement) => {
		const file = input.files?.[0];
		if (!file) return;
		void run('upload', 'upload', async () => {
			await uploadSubtitle(movieId, file, language);
			await reload();
		}).then(() => (input.value = '')); // so the same file can be chosen again
	};
	const search = (event: SubmitEvent) => {
		event.preventDefault();
		void run('search', 'search', async () => {
			found = undefined;
			found = await findSubtitles(movieId, imdb);
			if (!found.results.some((r) => r.language === wanted)) wanted = ['id', 'en'].find((l) => found?.results.some((r) => r.language === l)) ?? found.results[0]?.language ?? 'id';
		});
	};
	const add = (id: string) =>
		run(id, 'search', async () => {
			await fetchSubtitle(movieId, found?.film?.imdbId ?? '', id);
			await reload();
		});
	const remove = (id: string) =>
		run(id, 'list', async () => {
			await removeSubtitle(movieId, id);
			await reload();
		});

	const arrive = (section: HTMLElement) => {
		if (location.hash === '#subtitles') section.scrollIntoView();
	};
</script>

<section id="subtitles" {@attach arrive} aria-labelledby="subtitles-title" class="mt-14 max-w-4xl scroll-mt-6 border border-ink bg-ivory p-5 sm:p-6">
	<h2 id="subtitles-title" class="text-2xl font-bold">Subtitles</h2>
	<p class="mt-1 text-sm text-ink-soft">Changes here are saved straight away.</p>

	{#if have.error}<div class="mt-4"><LoadError error={have.error} retry={have.reload} /></div>
	{:else if have.data?.length}
		<ul class="mt-4" aria-label="This film's subtitles">
			{#each have.data as s (s.id)}
				<li class="flex items-center gap-4 border-t border-ink/20 py-3">
					<div class="min-w-0 flex-1"><p class="font-medium">{s.label}</p><p class="text-sm text-ink-soft [overflow-wrap:anywhere]">{s.filename}</p></div>
					<Button size="sm" variant="danger" aria-label="Remove {s.label}" disabled={Boolean(busy)} onclick={() => remove(s.id)}>Remove</Button>
				</li>
			{/each}
		</ul>
	{:else if have.data}<p class="mt-4">None yet.</p>{/if}
	{#if errors.list}<p role="alert" class="mt-2 text-sm font-medium text-burgundy-deep">{errors.list}</p>{/if}

	<h3 class="mt-6 border-t border-ink pt-4 text-xl font-bold">Upload a file</h3>
	<div class="mt-3 flex flex-wrap items-end gap-3">
		<FormField label="Language" class="w-56">{#snippet control(a)}<select {...a} class="field" bind:value={language}>{#each LANGUAGES as l (l)}<option value={l}>{names.of(l)}</option>{/each}</select>{/snippet}</FormField>
		<label class="inline-flex h-11 cursor-pointer items-center gap-2 border border-ink px-5 text-[0.95rem] font-medium transition-colors hover:bg-ink hover:text-ivory has-disabled:opacity-50 has-focus-visible:outline-2 has-focus-visible:outline-offset-2 has-focus-visible:outline-burgundy">
			<Upload size={18} aria-hidden="true" /> {busy === 'upload' ? 'Uploading…' : 'Choose an SRT or VTT file'}
			<input type="file" accept=".srt,.vtt" class="sr-only" disabled={Boolean(busy)} onchange={(e) => upload(e.currentTarget)} />
		</label>
	</div>
	{#if errors.upload}<p role="alert" class="mt-2 text-sm font-medium text-burgundy-deep">{errors.upload}</p>{/if}

	{#if online}
		<h3 class="mt-6 border-t border-ink pt-4 text-xl font-bold">Find online</h3>
		<form onsubmit={search} class="mt-3 flex flex-wrap items-end gap-3">
			<FormField label="IMDb link (optional)" class="min-w-0 flex-1 basis-64">{#snippet control(a)}<input {...a} class="field" placeholder="Only if the wrong film is found" bind:value={imdb} />{/snippet}</FormField>
			<Button type="submit" variant="outline" disabled={Boolean(busy)}><Search size={18} /> {busy === 'search' ? 'Searching…' : 'Search OpenSubtitles'}</Button>
		</form>
		<div role="status">
			{#if errors.search}<p class="mt-3 text-sm font-medium text-burgundy-deep">{errors.search}</p>{/if}
			{#if found && !found.film}<p class="mt-3">This film was not recognised by its title and year. Paste its IMDb link and search again.</p>
			{:else if found?.film}
				<p class="mt-3 text-sm">
					{found.results.length ? 'Found for' : 'No subtitles for'}
					<a class="link" href="https://www.imdb.com/title/{found.film.imdbId}/" target="_blank" rel="noreferrer">{found.film.title ? `${found.film.title} (${found.film.year})` : found.film.imdbId}</a>.
					{#if found.results.length}Best guesses for your file come first.{/if}
				</p>
			{/if}
		</div>
		{#if languages.length}
			<FormField label="Subtitle language" class="mt-4 w-56">{#snippet control(a)}<select {...a} class="field" bind:value={wanted}>{#each languages as [code, label] (code)}<option value={code}>{label}</option>{/each}</select>{/snippet}</FormField>
			<ul class="mt-3 max-h-96 overflow-y-auto" aria-label="Subtitles found online">
				{#each shown as r (r.id)}
					<li class="flex items-center gap-4 border-t border-ink/20 py-2">
						<p class="min-w-0 flex-1 text-sm [overflow-wrap:anywhere]">{r.release}</p>
						{#if added.has(r.id)}<span class="px-3 text-sm font-medium">Added</span>
						{:else}<Button size="sm" aria-label="Add {r.release}" disabled={Boolean(busy)} onclick={() => add(r.id)}>{busy === r.id ? 'Adding…' : 'Add'}</Button>{/if}
					</li>
				{/each}
			</ul>
		{/if}
	{/if}
</section>
