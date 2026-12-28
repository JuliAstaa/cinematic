<script lang="ts">
	import type { ApiError } from '#lib/services/api.ts';
	import Button from './Button.svelte';
	import Notice from './Notice.svelte';
	let { error, retry }: { error: ApiError; retry: () => void } = $props();
	const title = $derived(error.code === 'offline' ? 'The projector has lost power' : error.status === 404 ? 'Not in the archive' : 'This page could not be loaded');
</script>

<Notice {title} message={error.message} role="alert">
	{#if error.status === 404}<Button href="/movies">Browse all movies</Button>{:else}<Button onclick={retry}>Try again</Button>{/if}
</Notice>
