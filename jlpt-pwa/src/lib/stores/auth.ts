// src/lib/stores/auth.ts
import { writable } from 'svelte/store';

interface User {
	id: string;
	email: string;
	display_name: string;
	jlpt_target: number;
}

interface AuthState {
	isAuthenticated: boolean;
	user: User | null;
	loading: boolean;
}

function createAuthStore() {
	const { subscribe, set, update } = writable<AuthState>({
		isAuthenticated: false,
		user: null,
		loading: true
	});

	return {
		subscribe,
		setUser: (user: User | null) => {
			update(state => ({
				...state,
				user,
				isAuthenticated: !!user,
				loading: false
			}));
			if (user) {
				localStorage.setItem('user', JSON.stringify(user));
			}
		},
		logout: () => {
			localStorage.removeItem('access_token');
			localStorage.removeItem('user');
			set({ isAuthenticated: false, user: null, loading: false });
		},
		init: () => {
			const token = localStorage.getItem('access_token');
			const userStr = localStorage.getItem('user');
			if (token && userStr) {
				try {
					const user = JSON.parse(userStr);
					set({ isAuthenticated: true, user, loading: false });
				} catch {
					set({ isAuthenticated: false, user: null, loading: false });
				}
			} else {
				set({ isAuthenticated: false, user: null, loading: false });
			}
		}
	};
}

export const auth = createAuthStore();
