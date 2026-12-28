<script lang="ts">
	import KeyRound from '@lucide/svelte/icons/key-round';
	import Trash2 from '@lucide/svelte/icons/trash-2';
	import AdminHeading from '#lib/components/admin/AdminHeading.svelte';
	import Button from '#lib/components/ui/Button.svelte';
	import ConfirmDialog from '#lib/components/ui/ConfirmDialog.svelte';
	import FormField from '#lib/components/ui/FormField.svelte';
	import LoadError from '#lib/components/ui/LoadError.svelte';
	import SectionHeading from '#lib/components/ui/SectionHeading.svelte';
	import Skeleton from '#lib/components/ui/Skeleton.svelte';
	import { createUser, deleteUser, listUsers, resetPassword } from '#lib/services/admin.ts';
	import { toApiError } from '#lib/services/api.ts';
	import { resource } from '#lib/stores/resource.svelte.ts';
	import { session } from '#lib/stores/session.svelte.ts';
	import { toasts } from '#lib/stores/toast.svelte.ts';
	import type { User } from '#lib/types/index.ts';
	import { date } from '#lib/utils/format.ts';

	const users = resource(listUsers);
	const blank = { username: '', name: '', email: '', password: '' };
	const icon = 'grid size-10 place-items-center border border-transparent transition-colors hover:border-ink';

	let form = $state({ ...blank });
	let errors = $state.raw<Record<string, string>>({});
	let problem = $state('');
	let busy = $state(false);
	let doomed = $state.raw<User>();
	let resetting = $state.raw<User>();
	let password = $state('');
	let passwordError = $state('');

	async function add(event: SubmitEvent) {
		event.preventDefault();
		busy = true;
		problem = '';
		errors = {};
		try {
			const user = await createUser(form);
			form = { ...blank };
			toasts.show(`Created ${user.username}. Give them the password yourself.`);
			users.reload();
		} catch (e) {
			const error = toApiError(e);
			errors = error.fields;
			if (!Object.keys(errors).length) problem = error.message;
		}
		busy = false;
	}
	async function remove() {
		if (!doomed) return;
		busy = true;
		try {
			await deleteUser(doomed.id);
			toasts.show(`Deleted ${doomed.username}`);
		} catch (e) {
			toasts.show(toApiError(e).message, { tone: 'error' });
		}
		users.reload();
		busy = false;
		doomed = undefined;
	}
	async function reset(event: SubmitEvent) {
		event.preventDefault();
		if (!resetting) return;
		busy = true;
		passwordError = '';
		try {
			await resetPassword(resetting.id, password);
			toasts.show(`New password set for ${resetting.username}. They have been signed out.`);
			close();
		} catch (e) {
			const error = toApiError(e);
			passwordError = error.fields.password ?? error.message;
		}
		busy = false;
	}
	function close() {
		resetting = undefined;
		password = passwordError = '';
	}
	const open = (dialog: HTMLDialogElement) => {
		dialog.showModal();
		return () => dialog.close();
	};
</script>

<svelte:head><title>Users · Archive office</title></svelte:head>

<AdminHeading title="Users" />

<div class="grid gap-x-12 gap-y-12 xl:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
	<section class="min-w-0">
		<SectionHeading title="Accounts" />
		{#if users.data}
			<table class="ledger">
				<thead><tr><th>Name</th><th>Username</th><th>Role</th><th>Created</th><th><span class="sr-only">Actions</span></th></tr></thead>
				<tbody>
					{#each users.data as user (user.id)}
						<tr>
							<td><div class="min-w-0"><p class="font-display text-base font-bold">{user.name}{user.id === session.userId ? ' (you)' : ''}</p>{#if user.email}<p class="text-ink-soft [overflow-wrap:anywhere]">{user.email}</p>{/if}</div></td>
							<td data-label="Username">{user.username}</td>
							<td data-label="Role">{user.role === 'admin' ? 'Admin' : 'Viewer'}</td>
							<td data-label="Created">{date(user.createdAt)}</td>
							<td>
								{#if user.id === session.userId}
									<a class="link" href="/account">Change password</a>
								{:else}
									<div class="-ml-2.5 flex lg:ml-0 lg:justify-end">
										<button class={icon} aria-label="Reset password for {user.username}" title="Reset password" onclick={() => (resetting = user)}><KeyRound size={18} /></button>
										{#if user.role !== 'admin'}<button class="{icon} text-burgundy-deep" aria-label="Delete {user.username}" title="Delete" onclick={() => (doomed = user)}><Trash2 size={18} /></button>{/if}
									</div>
								{/if}
							</td>
						</tr>
					{/each}
				</tbody>
			</table>
		{:else if users.error}
			<LoadError error={users.error} retry={users.reload} />
		{:else}
			<p class="sr-only" role="status">Loading users</p>
			<Skeleton class="h-40" />
		{/if}
	</section>

	<section>
		<SectionHeading title="New user" />
		<form onsubmit={add} novalidate class="grid gap-5">
			<FormField label="Username" error={errors.username}>{#snippet control(a)}<input {...a} class="field" autocomplete="off" autocapitalize="none" spellcheck="false" bind:value={form.username} />{/snippet}</FormField>
			<FormField label="Name" error={errors.name} hint="Optional. The username is shown otherwise.">{#snippet control(a)}<input {...a} class="field" autocomplete="off" bind:value={form.name} />{/snippet}</FormField>
			<FormField label="Email" error={errors.email} hint="Optional.">{#snippet control(a)}<input {...a} class="field" type="email" autocomplete="off" bind:value={form.email} />{/snippet}</FormField>
			<FormField label="Password" error={errors.password} hint="At least 8 characters. They can change it after signing in.">{#snippet control(a)}<input {...a} class="field" type="password" autocomplete="new-password" bind:value={form.password} />{/snippet}</FormField>
			<p role="alert" class="font-medium text-burgundy-deep empty:hidden">{problem}</p>
			<div><Button type="submit" disabled={busy}>Create user</Button></div>
			<p class="text-sm text-ink-soft">New users can watch films and keep their own list. They cannot open these admin pages.</p>
		</form>
	</section>
</div>

{#if doomed}
	<ConfirmDialog title="Delete {doomed.username}?" message="Their account, list and progress will be removed, and they will be signed out. This cannot be undone." confirmText="Delete user" {busy} onconfirm={remove} oncancel={() => (doomed = undefined)} />
{/if}
{#if resetting}
	<dialog {@attach open} aria-labelledby="reset-title" oncancel={(e) => { e.preventDefault(); close(); }} class="m-auto w-[min(28rem,calc(100vw-2rem))] border border-ink bg-ivory p-6 text-ink shadow-print backdrop:bg-ink/60 sm:p-8">
		<h2 id="reset-title" class="text-2xl font-bold">New password for {resetting.username}</h2>
		<form onsubmit={reset} novalidate class="mt-5">
			<FormField label="New password" error={passwordError} hint="At least 8 characters.">{#snippet control(a)}<input {...a} class="field" type="password" autocomplete="new-password" bind:value={password} />{/snippet}</FormField>
			<div class="mt-7 flex justify-end gap-3"><Button variant="outline" onclick={close}>Cancel</Button><Button type="submit" disabled={busy}>Set password</Button></div>
		</form>
	</dialog>
{/if}
