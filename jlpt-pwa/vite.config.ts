import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vite';
import { VitePWA } from 'vite-plugin-pwa';
import tailwindcss from '@tailwindcss/vite';

export default defineConfig({
	plugins: [
		tailwindcss(),
		sveltekit(),
		VitePWA({
			registerType: 'autoUpdate',
			manifest: {
				name: 'JLPT PWA',
				short_name: 'JLPT',
				description: 'AI-powered JLPT study app',
				theme_color: '#3b82f6',
				background_color: '#ffffff',
				display: 'standalone',
				start_url: '/',
				icons: [
					{ src: '/icon-192x192.png', sizes: '192x192', type: 'image/png' },
					{ src: '/icon-512x512.png', sizes: '512x512', type: 'image/png' }
				]
			}
		})
	]
});
