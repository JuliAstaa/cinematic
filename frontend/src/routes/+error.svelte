<script lang="ts">
	import { page } from '$app/state';
	import Button from '#lib/components/ui/Button.svelte';
	import Notice from '#lib/components/ui/Notice.svelte';
</script>

<main class="page py-24">
	<Notice title={page.status === 404 ? 'This reel is missing' : 'Something went wrong'} message={page.status === 404 ? 'There is no page at this address.' : 'The page could not be shown. Try again from the front page.'}>
		<Button href="/">Go to the front page</Button>
	</Notice>
</main>
