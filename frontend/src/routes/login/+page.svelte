<script lang="ts">
	// The layout shows the sign-in page to visitors at every address, this one
	// included. Someone who gets this far is signed in, so send them home.
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	onMount(() => void goto('/', { replace: true }));
</script>
