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
		try {
			preview = await apiFetch(`/srs/preview/${key}`);
		} catch (e) {
			console.error('Failed to load preview:', e);
		} finally {
			loading = false;
		}
	}
	
	function submitReview(rating: number) {
		dispatch('review', { rating });
	}
	
	function handleKeydown(e: KeyboardEvent) {
		switch(e.key) {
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
	
	<!-- Answer buttons with preview -->
	<div class="grid grid-cols-4 gap-3">
		{#each ratings as rating}
			<button
				on:click={() => submitReview(rating.value)}
				class="{rating.color} text-white p-4 rounded-lg hover:opacity-90 transition"
			>
				<div class="font-semibold">{rating.label}</div>
				{#if preview}
					<div class="text-sm opacity-75">{getPreviewText(rating.key)}</div>
				{:else if loading}
					<div class="text-sm opacity-75">...</div>
				{/if}
			</button>
		{/each}
	</div>
	
	<div class="mt-4 text-center text-sm text-gray-500">
		Press 1-4 to rate • Space to show answer
	</div>
</div>
