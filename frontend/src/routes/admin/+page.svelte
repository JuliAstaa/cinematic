<script lang="ts">
	import Plus from '@lucide/svelte/icons/plus';
	import AdminHeading from '#lib/components/admin/AdminHeading.svelte';
	import MediaStatusLabel from '#lib/components/admin/MediaStatusLabel.svelte';
	import Poster from '#lib/components/movie/Poster.svelte';
	import Button from '#lib/components/ui/Button.svelte';
	import LoadError from '#lib/components/ui/LoadError.svelte';
	import ProgressRule from '#lib/components/ui/ProgressRule.svelte';
	import SectionHeading from '#lib/components/ui/SectionHeading.svelte';
	import Skeleton from '#lib/components/ui/Skeleton.svelte';
	import { getDashboard } from '#lib/services/admin.ts';
	import { resource } from '#lib/stores/resource.svelte.ts';
	import { uploads } from '#lib/stores/uploads.svelte.ts';
	import type { MediaStatus } from '#lib/types/index.ts';
	import { ago, fileSize } from '#lib/utils/format.ts';

	const board = resource(() => (void uploads.finished, getDashboard()));
	const statuses: MediaStatus[] = ['ready', 'processing', 'queued', 'failed'];
</script>

<svelte:head><title>Overview · Archive office</title></svelte:head>

<AdminHeading title="Overview"><Button href="/admin/movies/new"><Plus size={18} /> Add movie</Button></AdminHeading>

{#if board.data}
	{const d = $derived(board.data)}
	<dl class="grid grid-cols-2 gap-y-6 lg:grid-cols-4 lg:divide-x lg:divide-ink/40">
		{#each [['Movies', d.totalMovies.toLocaleString('en')], ['Hours of film', Math.round(d.totalRuntime / 60).toLocaleString('en')], ['Storage used', fileSize(d.storage.usedBytes)], ['Users', d.totalUsers.toLocaleString('en')]] as [label, value], i (label)}
			<div class={i ? 'lg:pl-6' : ''}>
				<dt class="text-sm text-ink-soft">{label}</dt>
				<dd class="mt-1 font-display text-4xl leading-none font-black sm:text-5xl">{value}</dd>
			</div>
		{/each}
	</dl>

	<div class="mt-12 grid gap-x-12 gap-y-12 xl:grid-cols-[3fr_2fr]">
		<section class="min-w-0">
			<SectionHeading title="Recently uploaded" href="/admin/movies" linkText="Manage movies" />
			<ul class="-mt-3">
				{#each d.recentMovies as movie (movie.id)}
					<li class="border-b border-ink/20">
						<a href="/admin/movies/{movie.id}/edit" class="group flex items-center gap-4 py-3">
							<Poster {movie} class="w-11 shrink-0" />
							<span class="min-w-0 flex-1"><span class="block font-display text-lg leading-tight font-bold group-hover:underline">{movie.title}</span><span class="text-sm text-ink-soft">{movie.releaseYear} · Added {ago(movie.addedAt)}</span></span>
							{#if movie.media}<span class="text-right text-sm"><MediaStatusLabel status={movie.media.status} empty={!movie.media.storagePath} />{#if movie.media.fileSize}<span class="numerals block text-ink-soft">{fileSize(movie.media.fileSize)}</span>{/if}</span>{/if}
						</a>
					</li>
				{/each}
			</ul>
		</section>
		<div class="grid content-start gap-y-12">
			<section>
				<SectionHeading title="Storage" href="/admin/media" linkText="View media" />
				{#if d.storage.capacityBytes}
				<ProgressRule value={d.storage.usedBytes} max={d.storage.capacityBytes} label="Storage used" />
				<p class="numerals mt-2 text-sm">{fileSize(d.storage.usedBytes)} of {fileSize(d.storage.capacityBytes)} used</p>
				{:else}<p class="numerals text-sm">{fileSize(d.storage.usedBytes)} in the film bucket</p>{/if}
				<dl class="mt-5 text-sm">
					{#each statuses as status (status)}
						<div class="flex justify-between border-t border-ink/20 py-2"><dt><MediaStatusLabel {status} /></dt><dd class="numerals">{d.mediaStatus[status]} {d.mediaStatus[status] === 1 ? 'file' : 'files'}</dd></div>
					{/each}
				</dl>
			</section>
			<section>
				<SectionHeading title="Recent activity" />
				<ol class="-mt-3 text-sm">
					{#each d.activities as a (a.id)}
						<li class="border-b border-ink/20 py-2.5"><p class="font-medium">{a.message}</p><p class="text-ink-soft">{a.actor}, {ago(a.at)}</p></li>
					{/each}
				</ol>
			</section>
		</div>
	</div>
{:else if board.error}
	<LoadError error={board.error} retry={board.reload} />
{:else}
	<p class="sr-only" role="status">Loading overview</p>
	<Skeleton class="h-20" /><Skeleton class="mt-12 h-80" />
{/if}
