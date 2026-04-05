<!-- src/lib/components/srs/ReviewCard.svelte -->
<script lang="ts">
	import { createEventDispatcher } from 'svelte';
	import { apiFetch } from '$lib/api/client';

	export let itemKey: string;
	export let itemType: string;
	
	const dispatch = createEventDispatcher();
	
	let preview: {
		again: string;
		hard: string;
		good: string;
		easy: string;
	} | null = null;
	let loading = true;
	let error: string | null = null;
	let showAnswer = false;
	
	// FSRS ratings
	const ratings = [
		{ value: 1, label: 'Again', key: 'again', color: 'bg-red-500' },
		{ value: 2, label: 'Hard', key: 'hard', color: 'bg-orange-500' },
		{ value: 3, label: 'Good', key: 'good', color: 'bg-blue-500' },
		{ value: 4, label: 'Easy', key: 'easy', color: 'bg-green-500' }
	];
	
	$: loadPreview(itemKey);
	
	function getPreviewText(key: string): string | undefined {
		if (!preview) return undefined;
		return preview[key as keyof typeof preview];
	}
	
	async function loadPreview(key: string) {
		loading = true;
		error = null;
		try {
			preview = await apiFetch(`/srs/preview/${key}`);
		} catch (e) {
			error = 'Failed to load preview. Please try again.';
			console.error('Failed to load preview:', e);
		} finally {
			loading = false;
		}
	}
	
	function submitReview(rating: number) {
		dispatch('review', { rating });
	}
	
	function toggleAnswer() {
		showAnswer = !showAnswer;
	}
	
	function handleKeydown(e: KeyboardEvent) {
		if (e.target instanceof HTMLInputElement || e.target instanceof HTMLTextAreaElement) {
			return;
		}
		
		switch(e.key) {
			case ' ': 
				e.preventDefault();
				toggleAnswer(); 
				break;
			case '1': submitReview(1); break;
			case '2': submitReview(2); break;
			case '3': submitReview(3); break;
			case '4': submitReview(4); break;
		}
	}
</script>

<svelte:window on:keydown={handleKeydown} />

<div class="bg-white rounded-lg shadow-lg p-8 max-w-2xl mx-auto">
	<!-- Card content (simplified for Phase 2) -->
	<div class="text-center mb-8">
		<div class="text-sm text-gray-500 mb-2 uppercase">{itemType}</div>
		<div class="text-4xl font-bold mb-4">{itemKey}</div>
		<div class="text-gray-600">Review this item</div>
	</div>
	
	{#if error}
		<div class="bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded mb-4" role="alert">
			<p class="font-bold">Error</p>
			<p>{error}</p>
			<button 
				on:click={() => loadPreview(itemKey)}
				class="mt-2 text-sm text-red-600 hover:text-red-800 underline"
			>
				Retry
			</button>
		</div>
	{/if}
	
	{#if showAnswer}
		<div class="mb-6 p-4 bg-gray-50 rounded-lg">
			<div class="text-center text-gray-600">Answer revealed</div>
		</div>
	{/if}
	
	<!-- Answer buttons with preview -->
	<div class="grid grid-cols-4 gap-3">
		{#each ratings as rating}
			<button
				on:click={() => submitReview(rating.value)}
				class="{rating.color} text-white p-4 rounded-lg hover:opacity-90 transition"
				disabled={!!error}
			>
				<div class="font-semibold">{rating.label}</div>
				{#if preview}
					<div class="text-sm opacity-75">{getPreviewText(rating.key)}</div>
				{:else if loading && !error}
					<div class="text-sm opacity-75">...</div>
				{:else if error}
					<div class="text-sm opacity-75">-</div>
				{/if}
			</button>
		{/each}
	</div>
	
	<div class="mt-4 text-center text-sm text-gray-500">
		Press 1-4 to rate • Space to {showAnswer ? 'hide' : 'show'} answer
	</div>
</div>
