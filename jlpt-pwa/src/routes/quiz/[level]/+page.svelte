<script lang="ts">
	import { page } from '$app/stores';
	import { onMount } from 'svelte';
	import { apiFetch } from '$lib/api/client';
	import { quizSession } from '$lib/stores/quiz';
	import { auth } from '$lib/stores/auth';
	import { goto } from '$app/navigation';
	import ExplainerStream from '$lib/components/quiz/ExplainerStream.svelte';

	const level = parseInt(($page.params.level as string).replace('N', ''));

	onMount(() => {
		if (!$auth.isAuthenticated) {
			goto('/auth/login');
			return;
		}
		loadQuestion();
	});

	async function loadQuestion() {
		quizSession.setLoading(true);
		try {
			const question = await apiFetch(`/quiz/next?level=${level}&mode=sequential`);
			quizSession.setQuestion(question);
		} catch (e) {
			console.error('Failed to load question:', e);
		} finally {
			quizSession.setLoading(false);
		}
	}

	async function submitAnswer(chosenIdx: number) {
		if (!$quizSession.currentQuestion) return;
		
		quizSession.setLoading(true);
		const startTime = Date.now();
		
		try {
			const result = await apiFetch('/quiz/answer', {
				method: 'POST',
				body: JSON.stringify({
					question_id: $quizSession.currentQuestion.id,
					chosen_idx: chosenIdx,
					time_taken_ms: Date.now() - startTime
				})
			});
			quizSession.setResult(result);
		} catch (e) {
			console.error('Failed to submit answer:', e);
		} finally {
			quizSession.setLoading(false);
		}
	}

	function nextQuestion() {
		quizSession.setResult(null);
		loadQuestion();
	}
</script>

<div class="max-w-2xl mx-auto">
	<h1 class="text-2xl font-bold mb-6">N{level} Quiz</h1>

	{#if $quizSession.isLoading && !$quizSession.currentQuestion}
		<div class="text-center py-10">Loading...</div>
	{:else if $quizSession.currentQuestion}
		<div class="bg-white rounded-lg shadow-md p-6">
			<div class="mb-4">
				<span class="text-sm text-gray-500">{$quizSession.currentQuestion.type}</span>
			</div>
			
			<h2 class="text-xl font-semibold mb-6">{$quizSession.currentQuestion.stem}</h2>
			
			{#if !$quizSession.answerResult}
				<div class="space-y-3">
					{#each $quizSession.currentQuestion.options as option}
						<button
							on:click={() => submitAnswer(option.index)}
							disabled={$quizSession.isLoading}
							class="w-full p-4 text-left border rounded-lg hover:bg-gray-50 disabled:opacity-50"
						>
							{option.text}
						</button>
					{/each}
				</div>
			{:else}
				<div class="space-y-3">
					{#each $quizSession.currentQuestion.options as option}
						<div class="w-full p-4 border rounded-lg" class:bg-green-100={option.index === 0} class:border-green-500={option.index === 0}>
							{option.text}
							{#if option.index === 0}
								<span class="ml-2 text-green-700 font-semibold">Correct</span>
							{/if}
						</div>
					{/each}
				</div>
				
				{#if !$quizSession.answerResult?.is_correct}
					<ExplainerStream answerId={$quizSession.answerResult?.answer_id || ''} visible={true} />
				{/if}
				
				<button on:click={nextQuestion} class="mt-6 w-full bg-blue-600 text-white py-3 rounded-lg hover:bg-blue-700">
					Next Question
				</button>
			{/if}
		</div>
	{/if}
</div>
