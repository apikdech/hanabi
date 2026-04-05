import { writable } from 'svelte/store';
import { browser } from '$app/environment';

interface User {
	id: string;
	email: string;
	display_name: string;
	jlpt_level: number;
}

interface AuthState {
	user: User | null;
	accessToken: string | null;
	isAuthenticated: boolean;
}

function createAuthStore() {
	const { subscribe, set, update } = writable<AuthState>({
		user: null,
		accessToken: null,
		isAuthenticated: false
	});

	return {
		subscribe,
		login: (user: User, accessToken: string) => {
			if (browser) {
				localStorage.setItem('access_token', accessToken);
			}
			set({ user, accessToken, isAuthenticated: true });
		},
		logout: () => {
			if (browser) {
				localStorage.removeItem('access_token');
			}
			set({ user: null, accessToken: null, isAuthenticated: false });
		},
		init: () => {
			if (browser) {
				const token = localStorage.getItem('access_token');
				if (token) {
					set({ user: null, accessToken: token, isAuthenticated: true });
				}
			}
		}
	};
}

export const auth = createAuthStore();
