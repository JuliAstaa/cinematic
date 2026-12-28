<script lang="ts">
	import ArrowLeft from '@lucide/svelte/icons/arrow-left';
	import Film from '@lucide/svelte/icons/film';
	import HardDrive from '@lucide/svelte/icons/hard-drive';
	import LayoutDashboard from '@lucide/svelte/icons/layout-dashboard';
	import Plus from '@lucide/svelte/icons/plus';
	import Users from '@lucide/svelte/icons/users';
	import { page } from '$app/state';
	import AccountMenu from '#lib/components/layout/AccountMenu.svelte';
	import Button from '#lib/components/ui/Button.svelte';
	import Notice from '#lib/components/ui/Notice.svelte';
	import { session } from '#lib/stores/session.svelte.ts';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();
	const sections = [
		{ href: '/admin', label: 'Overview', icon: LayoutDashboard },
		{ href: '/admin/movies', label: 'Movies', icon: Film },
		{ href: '/admin/movies/new', label: 'Add movie', icon: Plus },
		{ href: '/admin/media', label: 'Media', icon: HardDrive },
		{ href: '/admin/users', label: 'Users', icon: Users }
	];
	const path = $derived(page.url.pathname);
	const current = $derived(path.startsWith('/admin/movies/') && path !== '/admin/movies/new' ? '/admin/movies' : path);
</script>

<div class="lg:grid lg:min-h-screen lg:grid-cols-[14.5rem_minmax(0,1fr)]">
	<aside class="border-ink bg-olive-deep text-ivory lg:sticky lg:top-0 lg:flex lg:h-screen lg:flex-col lg:border-r">
		<div class="flex items-center justify-between px-4 pt-4 sm:px-6 lg:block lg:pt-7">
			<div>
				<a href="/admin" class="font-display text-2xl font-black">Cinémathèque</a>
				<p class="font-serif text-sm text-ivory/85 italic">Archive office</p>
			</div>
			<a href="/" class="flex h-11 items-center gap-2 text-sm underline-offset-4 hover:underline lg:hidden"><ArrowLeft size={16} /> Cinema</a>
		</div>
		<nav aria-label="Administration" class="mt-3 lg:mt-8">
			<ul class="flex border-t border-ivory/30 lg:block">
				{#each sections as s (s.href)}
					<li class="flex-1 lg:border-b lg:border-ivory/30">
						<a href={s.href} aria-current={current === s.href ? 'page' : undefined} class="flex h-15 flex-col items-center justify-center gap-1 text-xs font-medium whitespace-nowrap transition-colors focus-visible:-outline-offset-4 focus-visible:outline-current lg:h-12 lg:flex-row lg:justify-start lg:gap-2.5 lg:px-6 lg:text-base {current === s.href ? 'bg-paper text-ink' : 'hover:bg-ivory/10'}"><s.icon size={18} aria-hidden="true" />{s.label}</a>
					</li>
				{/each}
			</ul>
		</nav>
		<a href="/" class="mt-auto hidden h-14 items-center gap-2 px-6 text-sm underline-offset-4 hover:underline lg:flex"><ArrowLeft size={16} /> Back to the cinema</a>
	</aside>
	<div class="min-w-0">
		<div class="flex justify-end px-4 pt-4 sm:px-6 lg:px-10"><AccountMenu /></div>
		<main class="mx-auto max-w-[76rem] px-4 pt-4 pb-20 sm:px-6 lg:px-10">
			{#if session.user?.role === 'admin'}
				{@render children()}
			{:else}
				<div class="py-16"><Notice title="Staff only" message="This account can watch films but not manage the archive. Ask the admin if you need something changed."><Button href="/">Back to the cinema</Button></Notice></div>
			{/if}
		</main>
	</div>
</div>
