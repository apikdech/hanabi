// src/lib/api/client.ts
const API_BASE_URL = 'http://localhost:8080/api/v1';

export async function apiFetch(path: string, options: RequestInit = {}) {
	const token = localStorage.getItem('access_token');
	
	const headers: Record<string, string> = {
		'Content-Type': 'application/json',
		...options.headers as Record<string, string>
	};
	
	if (token) {
		headers['Authorization'] = `Bearer ${token}`;
	}

	const response = await fetch(`${API_BASE_URL}${path}`, {
		...options,
		headers
	});

	if (!response.ok) {
		const error = await response.text();
		throw new Error(error || `HTTP ${response.status}`);
	}

	// Return JSON if there's content, otherwise return null
	const contentType = response.headers.get('content-type');
	if (contentType && contentType.includes('application/json')) {
		return response.json();
	}
	
	const text = await response.text();
	if (text) {
		try {
			return JSON.parse(text);
		} catch {
			return text;
		}
	}
	return null;
}
