<script lang="ts">
	import Check from '@lucide/svelte/icons/check';
	import Clock from '@lucide/svelte/icons/clock';
	import LoaderCircle from '@lucide/svelte/icons/loader-circle';
	import TriangleAlert from '@lucide/svelte/icons/triangle-alert';
	import type { MediaStatus } from '#lib/types/index.ts';

	let { status, empty = false }: { status: MediaStatus; /** Nothing has been uploaded yet. */ empty?: boolean } = $props();
	const looks = {
		ready: { icon: Check, label: 'Ready', tone: 'text-olive-deep' },
		queued: { icon: Clock, label: 'Queued', tone: 'text-ink-soft' },
		processing: { icon: LoaderCircle, label: 'Processing', tone: 'text-ink' },
		failed: { icon: TriangleAlert, label: 'Failed', tone: 'text-burgundy-deep' }
	};
	const look = $derived(empty ? { ...looks.queued, label: 'No file yet' } : looks[status]);
</script>

<span class="inline-flex items-center gap-1.5 font-medium whitespace-nowrap {look.tone}"><look.icon size={16} aria-hidden="true" />{look.label}</span>
