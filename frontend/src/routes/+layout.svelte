<script lang="ts">
	import '../app.css';
	import UploadTray from '#lib/components/admin/UploadTray.svelte';
	import LoginPage from '#lib/components/layout/LoginPage.svelte';
	import LoadError from '#lib/components/ui/LoadError.svelte';
	import Toaster from '#lib/components/ui/Toaster.svelte';
	import { session } from '#lib/stores/session.svelte.ts';
	import { watchlist } from '#lib/stores/watchlist.svelte.ts';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();

	void session.load();
	$effect(() => {
		if (session.userId) void watchlist.load();
		else watchlist.reset();
	});
</script>

<svelte:head>
	<title>Cinémathèque</title>
</svelte:head>

{#if session.user}
	{@render children()}
{:else if session.error}
	<main class="page py-24"><LoadError error={session.error} retry={() => session.load()} /></main>
{:else if session.ready}
	<LoginPage />
{:else}
	<p role="status" class="grid min-h-screen place-items-center font-display text-3xl font-black">Cinémathèque</p>
{/if}
<!-- Both float above every page and stack, so neither hides the other. -->
<div class="pointer-events-none fixed inset-x-4 bottom-20 z-50 flex flex-col gap-2 lg:right-6 lg:bottom-6">
	<Toaster />
	<UploadTray />
</div>
