import { sveltekit } from '@sveltejs/kit/vite';
import adapter from '@sveltejs/adapter-node';
import tailwindcss from '@tailwindcss/vite';
import { defineConfig } from 'vite';

export default defineConfig({
	plugins: [
		tailwindcss(),
		// SvelteKit 3: konfigurasi lewat plugin (svelte.config.js sudah tidak dipakai)
		sveltekit({
			adapter: adapter()
		})
	],
	server: {
		port: 5173,
		// Semua request /api/* diteruskan ke Message-Processor-API (hindari CORS saat dev)
		proxy: {
			'/api': 'http://localhost:8080'
		}
	}
});
