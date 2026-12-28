<script lang="ts">
	let { class: extra = '' }: { class?: string } = $props();
</script>

<div class="animate-pulse bg-ink/10 {extra}" aria-hidden="true"></div>
