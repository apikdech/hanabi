<!-- src/routes/review/+page.svelte -->
<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { apiFetch } from '$lib/api/client';
	import { auth } from '$lib/stores/auth';
	import { srsSession } from '$lib/stores/srs';
	import ReviewCard from '$lib/components/srs/ReviewCard.svelte';

	onMount(async () => {
		if (!$auth.isAuthenticated) {
			goto('/auth/login');
			return;
		}
		await loadDueItems();
	});

	async function loadDueItems() {
		srsSession.setLoading(true);
		try {
			const response = await apiFetch('/srs/due?limit=20');
			srsSession.setQueue(response.items);
		} catch (e) {
			console.error('Failed to load due items:', e);
		} finally {
			srsSession.setLoading(false);
		}
	}

	async function handleReview(event: CustomEvent) {
		const { rating } = event.detail;
		const currentItem = $srsSession.queue[$srsSession.currentIndex];
		
		try {
			await apiFetch('/srs/review', {
				method: 'POST',
				body: JSON.stringify({
					item_key: currentItem.item_key,
					rating
				})
			});
			srsSession.advance();
		} catch (e) {
			console.error('Failed to submit review:', e);
		}
	}
</script>

<div class="max-w-4xl mx-auto py-8">
	<h1 class="text-2xl font-bold mb-6">SRS Review</h1>
	
	{#if $srsSession.isLoading}
		<div class="text-center py-10">
			<div class="animate-spin h-8 w-8 border-4 border-blue-600 border-t-transparent rounded-full mx-auto"></div>
		</div>
	{:else if $srsSession.queue.length === 0}
		<div class="text-center py-10 bg-white rounded-lg shadow">
			<h2 class="text-xl font-semibold mb-4">No cards due!</h2>
			<p class="text-gray-600 mb-4">You're all caught up. Great job!</p>
			<a href="/quiz/N5" class="text-blue-600 hover:underline">Take a quiz instead →</a>
		</div>
	{:else}
		<div class="mb-4 flex justify-between items-center">
			<div class="text-sm text-gray-500">
				Card {$srsSession.currentIndex + 1} of {$srsSession.queue.length}
			</div>
			<div class="w-48 h-2 bg-gray-200 rounded-full">
				<div 
					class="h-full bg-blue-600 rounded-full transition-all"
					style="width: {(($srsSession.currentIndex) / $srsSession.queue.length) * 100}%"
				></div>
			</div>
		</div>
		
		{#if $srsSession.currentIndex < $srsSession.queue.length}
			<ReviewCard
				itemKey={$srsSession.queue[$srsSession.currentIndex].item_key}
				itemType={$srsSession.queue[$srsSession.currentIndex].item_type}
				on:review={handleReview}
			/>
		{:else}
			<div class="text-center py-10 bg-white rounded-lg shadow">
				<h2 class="text-xl font-semibold mb-4">Review Complete!</h2>
				<p class="text-gray-600 mb-4">You reviewed {$srsSession.queue.length} cards.</p>
				<button 
					on:click={() => srsSession.reset()}
					class="bg-blue-600 text-white px-6 py-2 rounded hover:bg-blue-700"
				>
					Review More
				</button>
			</div>
		{/if}
	{/if}
</div>
