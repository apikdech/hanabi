// src/lib/api/sse.ts

export function connectSSE(
	url: string,
	onMessage: (chunk: string) => void,
	onComplete: () => void,
	onError: (error: string) => void
): () => void {
	const eventSource = new EventSource(url);

	eventSource.onmessage = (event) => {
		try {
			const data = JSON.parse(event.data);
			if (data.chunk) {
				onMessage(data.chunk);
			} else if (data.complete) {
				onComplete();
			} else if (data.error) {
				onError(data.error);
			}
		} catch (e) {
			// If we can't parse JSON, treat the whole data as a chunk
			onMessage(event.data);
		}
	};

	eventSource.onerror = () => {
		onError('Connection error');
		eventSource.close();
	};

	eventSource.onopen = () => {
		// Connection opened successfully
	};

	// Return cleanup function
	return () => {
		eventSource.close();
	};
}
