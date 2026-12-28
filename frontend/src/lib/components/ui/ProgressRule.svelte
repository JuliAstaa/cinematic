<script lang="ts">
	let { value, max, label }: { value: number; max: number; label: string } = $props();
	const percent = $derived(max > 0 ? Math.min(100, (value / max) * 100) : 0);
</script>

<div role="progressbar" aria-label={label} aria-valuenow={Math.round(percent)} aria-valuemin="0" aria-valuemax="100" class="h-1.5 bg-ink/20">
	<div class="h-full bg-burgundy" style:width="{percent}%"></div>
</div>
