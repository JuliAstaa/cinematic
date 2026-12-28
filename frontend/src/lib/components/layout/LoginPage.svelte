<script lang="ts">
	import Button from '#lib/components/ui/Button.svelte';
	import FormField from '#lib/components/ui/FormField.svelte';
	import { toApiError } from '#lib/services/api.ts';
	import { session } from '#lib/stores/session.svelte.ts';

	let username = $state('');
	let password = $state('');
	let problem = $state('');
	let busy = $state(false);
	let form: HTMLFormElement;

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		busy = true;
		problem = '';
		try {
			// The page that was asked for appears in place of this one.
			await session.signIn(username, password);
		} catch (e) {
			problem = toApiError(e).message;
			password = '';
			busy = false;
			form.querySelector<HTMLInputElement>('input[type=password]')?.focus();
		}
	}
</script>

<svelte:head><title>Sign in · Cinémathèque</title></svelte:head>

<main class="grid min-h-dvh grid-rows-[34dvh_1fr] lg:grid-cols-[1fr_minmax(26rem,34rem)] lg:grid-rows-1">
	<div class="relative overflow-hidden bg-olive-deep">
		<img src="/login.webp" alt="" class="absolute inset-0 size-full object-cover object-[54%_30%]" />
	</div>
	<div class="flex flex-col justify-center border-ink px-6 py-10 sm:px-12 lg:border-l">
		<h1 class="text-5xl leading-none font-black sm:text-6xl">Cinémathèque</h1>
		<p class="mt-2 font-serif italic">The Vintage Film Archive</p>
		<form bind:this={form} onsubmit={submit} class="mt-8 grid max-w-md gap-5 border-t border-ink pt-8">
			<FormField label="Username">{#snippet control(a)}<input {...a} class="field" name="username" autocomplete="username" autocapitalize="none" spellcheck="false" required bind:value={username} />{/snippet}</FormField>
			<FormField label="Password">{#snippet control(a)}<input {...a} class="field" type="password" name="password" autocomplete="current-password" required bind:value={password} />{/snippet}</FormField>
			<p role="alert" class="font-medium text-burgundy-deep empty:hidden">{problem}</p>
			<Button type="submit" disabled={busy}>{busy ? 'Signing in…' : 'Sign in'}</Button>
			<p class="text-sm text-ink-soft">Need an account, or forgot your password? Ask the admin of this archive.</p>
		</form>
	</div>
</main>
