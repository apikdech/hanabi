export function connectSSE(
	url: string,
	onMessage: (chunk: string) => void,
	onDone: () => void,
	onError?: (error: string) => void
): () => void {
	const eventSource = new EventSource(url, { withCredentials: true });

	eventSource.onmessage = (event) => {
		try {
			const data = JSON.parse(event.data);
			if (data.chunk) {
				onMessage(data.chunk);
			} else if (data.complete) {
				onDone();
			} else if (data.error) {
				if (onError) onError(data.error);
			} else {
				// If we can't parse JSON structure, treat the whole data as a chunk
				onMessage(event.data);
			}
		} catch (e) {
			// If we can't parse JSON, treat the whole data as a chunk
			onMessage(event.data);
		}
	};

	eventSource.addEventListener('done', () => {
		onDone();
		eventSource.close();
	});

	eventSource.addEventListener('error', (event: Event) => {
		const msgEvent = event as MessageEvent;
		if (onError) onError(msgEvent.data || 'Unknown error');
		eventSource.close();
	});

	return () => eventSource.close();
}
