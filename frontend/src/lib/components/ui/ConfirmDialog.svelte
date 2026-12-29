<script lang="ts">
	import Button from './Button.svelte';

	let { title, message, confirmText, cancelText = 'Cancel', busy = false, onconfirm, oncancel }: { title: string; message: string; confirmText: string; cancelText?: string; busy?: boolean; onconfirm: () => void; oncancel: () => void } = $props();

	const open = (dialog: HTMLDialogElement) => {
		dialog.showModal();
		return () => dialog.close();
	};
</script>

<dialog {@attach open} aria-labelledby="confirm-title" oncancel={(e) => { e.preventDefault(); if (!busy) oncancel(); }} class="m-auto w-[min(28rem,calc(100vw-2rem))] border border-ink bg-ivory p-6 text-ink shadow-print backdrop:bg-ink/60 sm:p-8">
	<h2 id="confirm-title" class="text-2xl font-bold">{title}</h2>
	<p class="mt-3 text-ink-soft">{message}</p>
	<div class="mt-7 flex flex-wrap justify-end gap-3">
		<Button variant="outline" onclick={oncancel} disabled={busy}>{cancelText}</Button>
		<Button onclick={onconfirm} disabled={busy}>{busy ? 'Working…' : confirmText}</Button>
	</div>
</dialog>
