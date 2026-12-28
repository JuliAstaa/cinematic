<script lang="ts">
	import Button from '#lib/components/ui/Button.svelte';
	import FormField from '#lib/components/ui/FormField.svelte';
	import SectionHeading from '#lib/components/ui/SectionHeading.svelte';
	import { toApiError } from '#lib/services/api.ts';
	import { changePassword } from '#lib/services/auth.ts';
	import { session } from '#lib/stores/session.svelte.ts';
	import { toasts } from '#lib/stores/toast.svelte.ts';
	import { date } from '#lib/utils/format.ts';

	let current = $state('');
	let next = $state('');
	let repeat = $state('');
	let errors = $state.raw<Record<string, string>>({});
	let problem = $state('');
	let busy = $state(false);

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		problem = '';
		errors = next === repeat ? {} : { repeat: 'The two new passwords do not match.' };
		if (errors.repeat) return;
		busy = true;
		try {
			await changePassword(current, next);
			current = next = repeat = '';
			toasts.show('Password changed. Other devices have been signed out.');
		} catch (e) {
			const error = toApiError(e);
			errors = error.fields;
			if (!Object.keys(errors).length) problem = error.message;
		}
		busy = false;
	}
</script>

<svelte:head><title>Your account · Cinémathèque</title></svelte:head>

<h1 class="text-5xl font-black sm:text-6xl">Your account</h1>
{#if session.user}
	<div class="mt-8 grid gap-x-12 gap-y-12 lg:grid-cols-2">
		<section>
			<SectionHeading title="Details" />
			<dl class="grid grid-cols-[7rem_1fr] gap-y-3">
				<dt class="text-ink-soft">Name</dt><dd>{session.user.name}</dd>
				<dt class="text-ink-soft">Username</dt><dd>{session.user.username}</dd>
				{#if session.user.email}<dt class="text-ink-soft">Email</dt><dd class="[overflow-wrap:anywhere]">{session.user.email}</dd>{/if}
				<dt class="text-ink-soft">Role</dt><dd>{session.user.role === 'admin' ? 'Admin' : 'Viewer'}</dd>
				<dt class="text-ink-soft">Since</dt><dd>{date(session.user.createdAt)}</dd>
			</dl>
		</section>
		<section>
			<SectionHeading title="Change password" />
			<form onsubmit={submit} class="grid max-w-md gap-5">
				<input type="hidden" name="username" autocomplete="username" value={session.user.username} />
				<FormField label="Current password" error={errors.currentPassword}>{#snippet control(a)}<input {...a} class="field" type="password" autocomplete="current-password" required bind:value={current} />{/snippet}</FormField>
				<FormField label="New password" error={errors.newPassword} hint="At least 8 characters.">{#snippet control(a)}<input {...a} class="field" type="password" autocomplete="new-password" required bind:value={next} />{/snippet}</FormField>
				<FormField label="Repeat new password" error={errors.repeat}>{#snippet control(a)}<input {...a} class="field" type="password" autocomplete="new-password" required bind:value={repeat} />{/snippet}</FormField>
				<p role="alert" class="font-medium text-burgundy-deep empty:hidden">{problem}</p>
				<div><Button type="submit" disabled={busy}>{busy ? 'Saving…' : 'Change password'}</Button></div>
			</form>
		</section>
	</div>
{/if}
