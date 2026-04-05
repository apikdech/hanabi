<!-- src/lib/components/word/WordInspector.svelte -->
<script lang="ts">
	import { onDestroy } from 'svelte';
	import { connectSSE } from '$lib/api/sse';

	export let word: string;
	export let level: number = 5;
	export let isOpen: boolean = false;

	let analysis: {
		word: string;
		reading: string;
		meaning: string;
		nuance: string;
		synonyms: Array<{ word: string; reading: string; difference: string }>;
		antonyms: Array<{ word: string; reading: string }>;
		examples: Array<{ jp: string; en: string; level: string }>;
		common_mistakes: string;
		jlpt_note: string;
	} | null = null;
	
	let loading = false;
	let error = '';
	let sseCleanup: (() => void) | null = null;
	let rawContent = '';

	$: if (isOpen && word) {
		loadAnalysis();
	}

	$: if (!isOpen) {
		sseCleanup?.();
		sseCleanup = null;
	}

	function loadAnalysis() {
		loading = true;
		error = '';
		rawContent = '';
		analysis = null;

		sseCleanup = connectSSE(
			`http://localhost:8080/api/v1/words/${encodeURIComponent(word)}?level=${level}`,
			(chunk: string) => {
				rawContent += chunk;
				// Try to parse partial JSON
				try {
					const parsed = JSON.parse(rawContent);
					analysis = parsed;
				} catch (e) {
					// Not complete yet, that's fine
				}
			},
			() => {
				loading = false;
				// Final parse
				try {
					analysis = JSON.parse(rawContent);
				} catch (e) {
					error = 'Failed to parse analysis';
				}
			},
			(err) => {
				error = err;
				loading = false;
			}
		);
	}

	onDestroy(() => {
		sseCleanup?.();
	});

	function close() {
		isOpen = false;
	}
</script>

{#if isOpen}
	<div class="fixed inset-0 z-50 flex items-end justify-center sm:items-center">
		<!-- Backdrop -->
		<div 
			class="absolute inset-0 bg-black/50 transition-opacity"
			on:click={close}
		></div>
		
		<!-- Panel -->
		<div class="relative bg-white rounded-t-lg sm:rounded-lg w-full max-w-2xl max-h-[90vh] overflow-y-auto shadow-xl transform transition-transform">
			<!-- Header -->
			<div class="sticky top-0 bg-white border-b p-4 flex justify-between items-center">
				<h2 class="text-xl font-bold">{word}</h2>
				<button on:click={close} class="text-gray-500 hover:text-gray-700">
					<svg class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
						<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
					</svg>
				</button>
			</div>
			
			<!-- Content -->
			<div class="p-4">
				{#if loading && !analysis}
					<div class="text-center py-8">
						<div class="animate-spin h-8 w-8 border-4 border-blue-600 border-t-transparent rounded-full mx-auto"></div>
						<p class="mt-4 text-gray-600">Analyzing...</p>
					</div>
				{:else if error}
					<div class="bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded">
						{error}
					</div>
				{:else if analysis}
					<div class="space-y-6">
						<!-- Basic Info -->
						<div class="text-center">
							<div class="text-3xl font-bold mb-2">{analysis.word}</div>
							<div class="text-xl text-gray-600 mb-1">{analysis.reading}</div>
							<div class="text-lg">{analysis.meaning}</div>
						</div>
						
						<!-- Nuance -->
						<div>
							<h3 class="font-semibold text-gray-700 mb-2">Nuance</h3>
							<p class="text-gray-600">{analysis.nuance}</p>
						</div>
						
						<!-- Examples -->
						<div>
							<h3 class="font-semibold text-gray-700 mb-2">Examples</h3>
							<div class="space-y-2">
								{#each analysis.examples as example}
									<div class="bg-gray-50 p-3 rounded">
										<div class="text-lg mb-1">{example.jp}</div>
										<div class="text-gray-600">{example.en}</div>
										<span class="text-xs text-gray-500">{example.level}</span>
									</div>
								{/each}
							</div>
						</div>
						
						<!-- Synonyms -->
						{#if analysis.synonyms.length > 0}
							<div>
								<h3 class="font-semibold text-gray-700 mb-2">Synonyms</h3>
								<div class="space-y-2">
									{#each analysis.synonyms as syn}
										<div class="bg-blue-50 p-2 rounded">
											<span class="font-medium">{syn.word}</span>
											<span class="text-gray-600">({syn.reading})</span>
											<p class="text-sm text-gray-600 mt-1">{syn.difference}</p>
										</div>
									{/each}
								</div>
							</div>
						{/if}
						
						<!-- Common Mistakes -->
						{#if analysis.common_mistakes}
							<div class="bg-yellow-50 border border-yellow-200 p-3 rounded">
								<h3 class="font-semibold text-yellow-800 mb-1">Common Mistakes</h3>
								<p class="text-yellow-700">{analysis.common_mistakes}</p>
							</div>
						{/if}
					</div>
				{/if}
			</div>
		</div>
	</div>
{/if}
