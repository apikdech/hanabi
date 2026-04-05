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
	loading: boolean;
}

function createAuthStore() {
	const { subscribe, set, update } = writable<AuthState>({
		user: null,
		accessToken: null,
		isAuthenticated: false,
		loading: true
	});

	return {
		subscribe,
		login: (user: User, accessToken: string) => {
			if (browser) {
				localStorage.setItem('access_token', accessToken);
				localStorage.setItem('user', JSON.stringify(user));
			}
			set({ user, accessToken, isAuthenticated: true, loading: false });
		},
		setUser: (user: User | null) => {
			update(state => ({
				...state,
				user,
				isAuthenticated: !!user,
				loading: false
			}));
			if (user && browser) {
				localStorage.setItem('user', JSON.stringify(user));
			}
		},
		logout: () => {
			if (browser) {
				localStorage.removeItem('access_token');
				localStorage.removeItem('user');
			}
			set({ user: null, accessToken: null, isAuthenticated: false, loading: false });
		},
		init: () => {
			if (browser) {
				const token = localStorage.getItem('access_token');
				const userStr = localStorage.getItem('user');
				if (token && userStr) {
					try {
						const user = JSON.parse(userStr);
						set({ user, accessToken: token, isAuthenticated: true, loading: false });
					} catch {
						set({ user: null, accessToken: null, isAuthenticated: false, loading: false });
					}
				} else {
					set({ user: null, accessToken: null, isAuthenticated: false, loading: false });
				}
			} else {
				set({ user: null, accessToken: null, isAuthenticated: false, loading: false });
			}
		}
	};
}

export const auth = createAuthStore();
