<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { HTMLAnchorAttributes, HTMLButtonAttributes } from 'svelte/elements';

	type Props = {
		variant?: 'primary' | 'outline' | 'light' | 'quiet' | 'danger';
		size?: 'md' | 'sm';
		children: Snippet;
	} & (({ href: string } & HTMLAnchorAttributes) | ({ href?: undefined } & HTMLButtonAttributes));

	let { variant = 'primary', size = 'md', children, class: extra = '', ...rest }: Props = $props();

	const looks = {
		primary: 'bg-burgundy text-ivory border-burgundy hover:bg-burgundy-deep hover:border-burgundy-deep',
		outline: 'border-ink text-ink hover:bg-ink hover:text-ivory',
		light: 'border-ivory/60 text-ivory hover:bg-ivory hover:text-ink', // on dark pages
		quiet: 'border-transparent text-ink hover:border-ink/40',
		danger: 'border-burgundy text-burgundy-deep hover:bg-burgundy hover:text-ivory'
	};
	const sizes = { md: 'h-11 px-5 text-[0.95rem]', sm: 'h-9 px-3 text-sm' };
	const classes = $derived(
		`inline-flex shrink-0 items-center justify-center gap-2 border font-sans font-medium whitespace-nowrap transition-colors disabled:opacity-50 ${looks[variant]} ${sizes[size]} ${extra}`
	);
</script>

{#if rest.href !== undefined}
	<a class={classes} {...rest as HTMLAnchorAttributes}>{@render children()}</a>
{:else}
	<button type="button" class={classes} {...rest as HTMLButtonAttributes}>{@render children()}</button>
{/if}
