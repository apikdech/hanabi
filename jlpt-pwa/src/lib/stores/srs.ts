// src/lib/stores/srs.ts
import { writable, derived } from 'svelte/store';

interface SRSItem {
	item_key: string;
	item_type: string;
	item_id: number;
	state: number;
}

interface SRSState {
	queue: SRSItem[];
	currentIndex: number;
	isLoading: boolean;
}

function createSRSStore() {
	const { subscribe, set, update } = writable<SRSState>({
		queue: [],
		currentIndex: 0,
		isLoading: false
	});

	return {
		subscribe,
		setQueue: (queue: SRSItem[]) => {
			set({ queue, currentIndex: 0, isLoading: false });
		},
		advance: () => {
			update(s => ({ ...s, currentIndex: s.currentIndex + 1 }));
		},
		setLoading: (loading: boolean) => {
			update(s => ({ ...s, isLoading: loading }));
		},
		reset: () => {
			set({ queue: [], currentIndex: 0, isLoading: false });
		}
	};
}

const store = createSRSStore();

export const currentItem = derived(store, $s => $s.queue[$s.currentIndex] || null);
export const remaining = derived(store, $s => $s.queue.length - $s.currentIndex);
export const isComplete = derived(store, $s => $s.currentIndex >= $s.queue.length);

export const srsSession = store;
