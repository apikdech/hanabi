import { browser } from '$app/environment';

const API_BASE = 'http://localhost:8080/api/v1';

function getToken(): string | null {
	if (!browser) return null;
	return localStorage.getItem('access_token');
}

export async function apiFetch(path: string, options: RequestInit = {}) {
	const token = getToken();
	const headers: Record<string, string> = {
		'Content-Type': 'application/json',
		...options.headers as Record<string, string>
	};
	
	if (token) {
		headers['Authorization'] = `Bearer ${token}`;
	}

	const response = await fetch(`${API_BASE}${path}`, {
		...options,
		headers,
		credentials: 'include'
	});

	if (!response.ok) {
		const error = await response.text();
		throw new Error(error);
	}

	return response.json();
}
