<script lang="ts">
	import Check from '@lucide/svelte/icons/check';
	import type { Track } from '#lib/types/index.ts';
	let { title, options, value, onselect }: { title: string; options: Track[]; value: string; onselect: (id: string) => void } = $props();
	const name = $props.id();
</script>

<fieldset>
	<legend class="mb-1 w-full border-b border-ivory/30 pb-1 font-display text-lg font-bold">{title}</legend>
	{#each options as option (option.id)}
		<label class="flex min-h-10 cursor-pointer items-center gap-2 px-1 text-sm transition-colors hover:bg-ivory/10 has-focus-visible:outline-2 has-focus-visible:outline-mustard {option.id === value ? 'font-semibold' : 'text-ivory/80'}">
			<input type="radio" class="sr-only" {name} value={option.id} checked={option.id === value} onchange={() => onselect(option.id)} />
			<Check size={16} class={option.id === value ? 'text-mustard' : 'invisible'} aria-hidden="true" />{option.label}
		</label>
	{/each}
</fieldset>
