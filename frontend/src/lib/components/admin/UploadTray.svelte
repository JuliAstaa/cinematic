<script lang="ts">
	import ChevronDown from '@lucide/svelte/icons/chevron-down';
	import ChevronUp from '@lucide/svelte/icons/chevron-up';
	import RotateCw from '@lucide/svelte/icons/rotate-cw';
	import X from '@lucide/svelte/icons/x';
	import { page } from '$app/state';
	import ConfirmDialog from '#lib/components/ui/ConfirmDialog.svelte';
	import ProgressRule from '#lib/components/ui/ProgressRule.svelte';
	import { session } from '#lib/stores/session.svelte.ts';
	import { uploads, type Upload } from '#lib/stores/uploads.svelte.ts';
	import { fileSize, plural } from '#lib/utils/format.ts';

	let open = $state(true);
	let doomed = $state.raw<Upload>();

	const percent = $derived(uploads.current && Math.floor(uploads.current.sent * 100));
	const failed = $derived(uploads.items.filter((u) => u.state === 'failed').length);
	const heading = $derived(
		uploads.busy ? `Uploading, ${percent ?? 0}%${uploads.waiting ? `, ${uploads.waiting} waiting` : ''}` : failed ? `${plural(failed, 'upload')} failed` : 'Upload finished'
	);
	// Films play without anything on top of them.
	const shown = $derived(uploads.items.length > 0 && session.user?.role === 'admin' && !page.url.pathname.startsWith('/watch/'));
	// Still unfinished when the question is answered? It may have arrived meanwhile.
	const asking = $derived(doomed && uploads.items.some((u) => u.id === doomed?.id && (u.state === 'sending' || u.state === 'waiting')));

	// Shows progress in the browser's tab, for when another tab is in front.
	$effect(() => {
		void page.url.href;
		const title = document.title.replace(/^\d+% · /, '');
		document.title = percent === undefined ? title : `${percent}% · ${title}`;
	});

	function detail(u: Upload) {
		if (u.state === 'waiting') return `Waiting, ${fileSize(u.file.size)}`;
		if (u.state === 'done') return `Uploaded, ${fileSize(u.file.size)}`;
		if (u.state === 'failed') return u.problem;
		return u.sent < 1 ? `${Math.floor(u.sent * 100)}% of ${fileSize(u.file.size)}` : 'Finishing: the server is storing the file';
	}
	const icon = 'grid size-9 shrink-0 place-items-center border border-transparent transition-colors hover:border-ink';
</script>

<svelte:window onbeforeunload={(e) => { if (uploads.busy) e.preventDefault(); }} />

<p class="sr-only" role="status">{uploads.busy || !uploads.items.length ? '' : heading}</p>

{#if shown}
	<section aria-label="Uploads" class="pointer-events-auto w-full max-w-sm self-end border border-ink bg-ivory text-sm text-ink shadow-print">
		<div class="flex items-center pr-1">
			<button class="flex h-11 min-w-0 flex-1 items-center gap-2 px-4 text-left font-semibold" aria-expanded={open} onclick={() => (open = !open)}>
				<span class="numerals min-w-0 flex-1 truncate">{heading}</span>{#if open}<ChevronDown size={18} aria-hidden="true" />{:else}<ChevronUp size={18} aria-hidden="true" />{/if}
			</button>
			{#if !uploads.busy}<button class={icon} aria-label="Close uploads" title="Close" onclick={() => uploads.clear()}><X size={16} /></button>{/if}
		</div>
		{#if open}
			<ul class="max-h-60 overflow-y-auto border-t border-ink/30">
				{#each uploads.items as u (u.id)}
					<li class="border-b border-ink/15 py-2 pr-1 pl-4 last:border-0">
						<div class="flex items-center">
							<div class="min-w-0 flex-1">
								<a class="block truncate font-medium underline-offset-4 hover:underline" href="/admin/movies/{u.movieId}/edit">{u.title}</a>
								<p class="numerals {u.state === 'failed' ? 'text-burgundy-deep' : 'text-ink-soft'}">{detail(u)}</p>
							</div>
							{#if u.state === 'failed'}<button class={icon} aria-label="Try {u.title} again" title="Try again" onclick={() => uploads.retry(u.id)}><RotateCw size={16} /></button>{/if}
							{#if u.state === 'sending' || u.state === 'waiting'}
								<button class={icon} aria-label="Cancel upload of {u.title}" title="Cancel" onclick={() => (doomed = u)}><X size={16} /></button>
							{:else if uploads.items.length > 1}
								<button class={icon} aria-label="Remove {u.title} from this list" title="Remove" onclick={() => uploads.remove(u.id)}><X size={16} /></button>
							{/if}
						</div>
						{#if u.state === 'sending'}<div class="mt-2 mr-3"><ProgressRule value={u.sent} max={1} label="Upload of {u.title}" /></div>{/if}
					</li>
				{/each}
			</ul>
			{#if uploads.busy}<p class="border-t border-ink/30 px-4 py-2 text-ink-soft">You can use other pages and tabs. Just keep this tab open.</p>{/if}
		{/if}
	</section>
{/if}

{#if doomed && asking}
	<ConfirmDialog title="Cancel this upload?" message="{doomed.title} stays in the archive, but this file will have to be uploaded from the start." confirmText="Cancel upload" cancelText="Keep uploading" onconfirm={() => { if (doomed) uploads.remove(doomed.id); doomed = undefined; }} oncancel={() => (doomed = undefined)} />
{/if}
