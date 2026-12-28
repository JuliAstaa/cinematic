<script lang="ts">
	import Footer from '#lib/components/layout/Footer.svelte';
	import Masthead from '#lib/components/layout/Masthead.svelte';
	import type { LayoutProps } from './$types';
	let { children }: LayoutProps = $props();
</script>

<Masthead />
<main class="page pt-6 lg:pt-8">{@render children()}</main>
<Footer />
