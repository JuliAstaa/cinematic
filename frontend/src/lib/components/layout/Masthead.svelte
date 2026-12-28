<script lang="ts">
	import Search from '@lucide/svelte/icons/search';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { session } from '#lib/stores/session.svelte.ts';
	import { date } from '#lib/utils/format.ts';
	import AccountMenu from './AccountMenu.svelte';
	import { isCurrent, links } from './nav.ts';

	const front = $derived(page.url.pathname === '/');
	const visible = $derived(links.filter((l) => !l.admin || session.user?.role === 'admin'));
	const today = date(new Date().toISOString());

	function search(event: SubmitEvent) {
		event.preventDefault();
		const form = event.currentTarget as HTMLFormElement;
		const q = String(new FormData(form).get('q') ?? '').trim();
		form.reset();
		void goto(q ? `/movies?q=${encodeURIComponent(q)}` : '/movies');
	}
</script>

<header class="page pt-3">
	<div class="flex items-center justify-between gap-3">
		{#if front}
			<p class="hidden text-sm text-ink-soft sm:block">{today}</p>
			<p class="font-serif text-sm whitespace-nowrap italic sm:text-base">The Vintage Film Archive</p>
		{:else}
			<a href="/" class="font-display text-2xl font-black sm:text-3xl">Cinémathèque</a>
		{/if}
		<AccountMenu />
	</div>
	{#if front}
		<a href="/" class="block py-2 text-center font-display text-[13.6vw] leading-none font-black tracking-tight sm:py-3 xl:text-[11rem]">Cinémathèque</a>
	{/if}

	<div class="mt-2 hidden items-center justify-between gap-6 border-y border-ink lg:flex">
		<nav aria-label="Main">
			<ul class="flex">
				{#each visible as link (link.href)}
					{const current = $derived(isCurrent(link.href, page.url.pathname))}
					<li><a href={link.href} aria-current={current ? 'page' : undefined} class="block px-5 py-3 font-medium transition-colors {current ? 'bg-ink text-ivory' : 'hover:text-burgundy'}">{link.label}</a></li>
				{/each}
			</ul>
		</nav>
		<form role="search" onsubmit={search} class="flex items-center gap-2 border-l border-ink/40 pl-4">
			<Search size={18} aria-hidden="true" />
			<input name="q" type="search" aria-label="Search the archive" placeholder="Search title, director or cast" class="h-11 w-72 bg-transparent placeholder:text-ink-soft" />
		</form>
	</div>
	<div class="mt-2 border-t border-ink lg:hidden"></div>
</header>

<!-- Small screens: the same links within thumb reach. -->
<nav aria-label="Main" class="fixed inset-x-0 bottom-0 z-40 border-t border-ink bg-ivory pb-[env(safe-area-inset-bottom)] lg:hidden">
	<ul class="flex">
		{#each visible as link (link.href)}
			{const current = $derived(isCurrent(link.href, page.url.pathname))}
			<li class="flex-1">
				<a href={link.href} aria-current={current ? 'page' : undefined} class="flex h-16 flex-col items-center justify-center gap-1 text-xs font-medium {current ? 'bg-ink text-ivory' : ''}"><link.icon size={20} aria-hidden="true" />{link.label}</a>
			</li>
		{/each}
	</ul>
</nav>
