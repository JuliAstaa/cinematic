interface Toast {
	id: number;
	message: string;
	tone: 'info' | 'error';
	action?: { label: string; run: () => void };
}

class Toasts {
	items = $state.raw<Toast[]>([]);
	#next = 0;

	show(message: string, options: Partial<Pick<Toast, 'tone' | 'action'>> = {}) {
		const id = this.#next++;
		this.items = [...this.items.slice(-2), { id, message, tone: 'info', ...options }];
		setTimeout(() => this.dismiss(id), 6000);
	}
	dismiss(id: number) {
		this.items = this.items.filter((t) => t.id !== id);
	}
}

export const toasts = new Toasts();
