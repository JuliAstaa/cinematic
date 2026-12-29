<script lang="ts">
	import AdminHeading from '#lib/components/admin/AdminHeading.svelte';
	import MediaStatusLabel from '#lib/components/admin/MediaStatusLabel.svelte';
	import LoadError from '#lib/components/ui/LoadError.svelte';
	import Notice from '#lib/components/ui/Notice.svelte';
	import Skeleton from '#lib/components/ui/Skeleton.svelte';
	import { listMedia } from '#lib/services/admin.ts';
	import { resource } from '#lib/stores/resource.svelte.ts';
	import { uploads } from '#lib/stores/uploads.svelte.ts';
	import type { MediaStatus } from '#lib/types/index.ts';
	import { fileSize, plural } from '#lib/utils/format.ts';

	const unknown = 'Not read'; // details come from processing, which uploaded files do not go through
	let q = $state('');
	let status = $state<MediaStatus | ''>('');
	const media = resource(() => (void uploads.finished, listMedia()));
	const shown = $derived(
		(media.data ?? []).filter((f) => (!status || f.status === status) && `${f.filename}\n${f.movieTitle}`.toLowerCase().includes(q.trim().toLowerCase()))
	);
	const total = $derived(shown.reduce((sum, f) => sum + f.fileSize, 0));

	// New uploads move through the queue, so keep the statuses fresh while any are pending.
	const pending = $derived(media.data?.some((f) => f.storagePath && (f.status === 'queued' || f.status === 'processing')) ?? false);
	$effect(() => {
		if (!pending) return;
		const timer = setInterval(() => !document.hidden && media.reload(), 5000);
		return () => clearInterval(timer);
	});
</script>

<svelte:head><title>Media · Archive office</title></svelte:head>

<AdminHeading title="Media" />

{#if media.data}
	<div class="grid gap-3 sm:grid-cols-[2fr_1fr]">
		<label><span class="mb-1 block text-sm">Search</span><input class="field" type="search" placeholder="File name or movie" bind:value={q} /></label>
		<label><span class="mb-1 block text-sm">Status</span><select class="field" bind:value={status}><option value="">All statuses</option><option value="ready">Ready</option><option value="processing">Processing</option><option value="queued">Queued</option><option value="failed">Failed</option></select></label>
	</div>
	<p class="numerals py-4 text-sm text-ink-soft">{plural(shown.length, 'file')}, {shown.length ? fileSize(total) : 'nothing stored'}</p>
	{#if shown.length}
		<table class="ledger">
			<thead><tr><th>File</th><th>Format</th><th>Resolution</th><th>Video</th><th>Audio</th><th>Size</th><th>Status</th></tr></thead>
			<tbody>
				{#each shown as f (f.id)}
					<tr>
						<td class="lg:max-w-80"><div class="min-w-0"><a class="font-semibold underline-offset-4 [overflow-wrap:anywhere] hover:underline" href="/admin/movies/{f.movieId}/edit">{f.filename || f.movieTitle}</a><p class="text-ink-soft [overflow-wrap:anywhere]">{f.storagePath}</p></div></td>
						<td data-label="Format">{f.format || 'None'}</td>
						<td data-label="Resolution" class="numerals">{f.resolution || unknown}</td>
						<td data-label="Video">{f.videoCodec || unknown}</td>
						<td data-label="Audio">{f.audioCodec || unknown}</td>
						<td data-label="Size" class="numerals whitespace-nowrap">{fileSize(f.fileSize)}</td>
						<td data-label="Status"><MediaStatusLabel status={f.status} empty={!f.storagePath} /></td>
					</tr>
				{/each}
			</tbody>
		</table>
	{:else}
		<Notice title="No matching files" message="Try another file name or status." />
	{/if}
{:else if media.error}
	<LoadError error={media.error} retry={media.reload} />
{:else}
	<p class="sr-only" role="status">Loading media</p>
	<Skeleton class="h-96" />
{/if}
