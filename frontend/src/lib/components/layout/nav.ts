import Bookmark from '@lucide/svelte/icons/bookmark';
import Film from '@lucide/svelte/icons/film';
import House from '@lucide/svelte/icons/house';
import LayoutDashboard from '@lucide/svelte/icons/layout-dashboard';

export const links = [
	{ href: '/', label: 'Home', icon: House },
	{ href: '/movies', label: 'Movies', icon: Film },
	{ href: '/my-list', label: 'My List', icon: Bookmark },
	{ href: '/admin', label: 'Admin', icon: LayoutDashboard, admin: true }
];

export const isCurrent = (href: string, pathname: string) => (href === '/' ? pathname === '/' : pathname === href || pathname.startsWith(`${href}/`));
