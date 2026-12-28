<script lang="ts">
	// A label, its control and its message, wired together for assistive technology.
	import type { Snippet } from 'svelte';
	interface Control {
		id: string;
		'aria-invalid': 'true' | undefined;
		'aria-describedby': string | undefined;
	}
	let { label, error, hint, class: extra = '', control }: { label: string; error?: string; hint?: string; class?: string; control: Snippet<[Control]> } = $props();
	const id = $props.id();
</script>

<div class={extra}>
	<label for={id} class="mb-1 block text-sm font-medium">{label}</label>
	{@render control({ id, 'aria-invalid': error ? 'true' : undefined, 'aria-describedby': error || hint ? `${id}-note` : undefined })}
	{#if error || hint}<p id="{id}-note" class="mt-1 text-sm {error ? 'font-medium text-burgundy-deep' : 'text-ink-soft'}">{error || hint}</p>{/if}
</div>
