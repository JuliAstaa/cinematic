<script lang="ts">
	import LogOut from '@lucide/svelte/icons/log-out';
	import { toApiError } from '#lib/services/api.ts';
	import { session } from '#lib/stores/session.svelte.ts';
	import { toasts } from '#lib/stores/toast.svelte.ts';
	import { uploads } from '#lib/stores/uploads.svelte.ts';

	async function leave() {
		if (uploads.busy && !confirm('A film is still uploading. Sign out and cancel the upload?')) return;
		try {
			await session.signOut();
			uploads.clear();
		} catch (e) {
			toasts.show(toApiError(e).message, { tone: 'error' });
		}
	}
</script>

{#if session.user}
	<div class="flex min-w-0 items-center gap-1 text-sm">
		<a href="/account" class="flex h-11 min-w-0 items-center gap-2 underline-offset-4 hover:underline" aria-label="Your account, {session.user.name}">
			<span class="grid size-8 shrink-0 place-items-center rounded-full bg-olive-deep text-xs font-semibold text-ivory" aria-hidden="true">{session.user.avatar}</span>
			<span class="max-w-24 truncate sm:max-w-48">{session.user.name}</span>
		</a>
		<button class="grid size-11 shrink-0 place-items-center transition-colors hover:text-burgundy" aria-label="Sign out" title="Sign out" onclick={leave}><LogOut size={18} /></button>
	</div>
{/if}
