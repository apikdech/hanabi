import { build, files, version } from '$service-worker';
import { precacheAndRoute, cleanupOutdatedCaches } from 'workbox-precaching';
import { registerRoute } from 'workbox-routing';
import { CacheFirst, StaleWhileRevalidate, NetworkOnly } from 'workbox-strategies';
import { ExpirationPlugin } from 'workbox-expiration';
import { BackgroundSyncPlugin } from 'workbox-background-sync';

cleanupOutdatedCaches();
precacheAndRoute([
	...build.map(f => ({ url: f, revision: version })),
	...files.map(f => ({ url: f, revision: version }))
]);

// Cache static assets
registerRoute(
	({ request }) => request.destination === 'style' || request.destination === 'script',
	new CacheFirst({
		cacheName: 'static-v1',
		plugins: [new ExpirationPlugin({ maxAgeSeconds: 30 * 24 * 60 * 60 })]
	})
);

// Cache images
registerRoute(
	({ request }) => request.destination === 'image',
	new CacheFirst({
		cacheName: 'images-v1',
		plugins: [new ExpirationPlugin({ maxEntries: 100, maxAgeSeconds: 30 * 24 * 60 * 60 })]
	})
);

// Cache API data
registerRoute(
	({ url }) => url.pathname.startsWith('/api/v1/words'),
	new StaleWhileRevalidate({ cacheName: 'api-data-v1' })
);

// Background sync for quiz answers
registerRoute(
	({ url }) => url.pathname === '/api/v1/quiz/answer',
	new NetworkOnly({
		plugins: [new BackgroundSyncPlugin('answer-queue', { maxRetentionTime: 24 * 60 })]
	}),
	'POST'
);

// LLM calls - network only
registerRoute(
	({ url }) => url.pathname.startsWith('/api/v1/llm'),
	new NetworkOnly()
);
