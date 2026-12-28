<script lang="ts">
	import X from '@lucide/svelte/icons/x';
	import { fly } from 'svelte/transition';
	import { toasts } from '#lib/stores/toast.svelte.ts';
</script>

<div role="status" aria-live="polite" class="pointer-events-none fixed inset-x-4 bottom-20 z-50 flex flex-col items-center gap-2 lg:bottom-6">
	{#each toasts.items as toast (toast.id)}
		<div transition:fly={{ y: 12, duration: 180 }} class="pointer-events-auto flex max-w-full items-center gap-4 border py-1 pr-1 pl-4 text-sm text-ivory shadow-print {toast.tone === 'error' ? 'border-burgundy-deep bg-burgundy-deep' : 'border-ink bg-ink'}">
			<span class="min-w-0 py-2">{toast.message}</span>
			{#if toast.action}
				<button class="h-9 shrink-0 px-2 font-semibold text-paper underline underline-offset-4" onclick={() => { toast.action?.run(); toasts.dismiss(toast.id); }}>{toast.action.label}</button>
			{/if}
			<button class="grid size-9 shrink-0 place-items-center" aria-label="Dismiss" onclick={() => toasts.dismiss(toast.id)}><X size={16} /></button>
		</div>
	{/each}
</div>
