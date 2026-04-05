<script lang="ts" module>
	export interface Evaluation {
		score: number;
		is_grammatically_correct: boolean;
		grammar_feedback: string;
		naturalness_feedback: string;
		corrected_sentence: string | null;
		encouragement: string;
	}
</script>

<script lang="ts">

	interface Props {
		evaluation?: Evaluation | null;
		loading?: boolean;
	}

	let { evaluation = null, loading = false }: Props = $props();

	let stars = $derived(evaluation ? '★'.repeat(evaluation.score) + '☆'.repeat(5 - evaluation.score) : '');
</script>

<div class="mt-6">
	{#if loading}
		<div class="text-center py-8">
			<div class="animate-pulse space-y-4">
				<div class="h-4 bg-gray-200 rounded w-3/4 mx-auto"></div>
				<div class="h-4 bg-gray-200 rounded w-1/2 mx-auto"></div>
			</div>
		</div>
	{:else if evaluation}
		<div class="bg-white border rounded-lg p-6 shadow-sm" class:border-green-500={evaluation.is_grammatically_correct} class:border-red-500={!evaluation.is_grammatically_correct}>
			<!-- Score -->
			<div class="text-center mb-6">
				<div class="text-4xl mb-2">{stars}</div>
				<div class="text-sm text-gray-600">Score: {evaluation.score}/5</div>
			</div>

			<!-- Grammar -->
			<div class="mb-4">
				<h4 class="font-semibold text-gray-700 mb-2">Grammar Feedback</h4>
				<p class="text-gray-600">{evaluation.grammar_feedback}</p>
			</div>

			<!-- Naturalness -->
			<div class="mb-4">
				<h4 class="font-semibold text-gray-700 mb-2">Naturalness</h4>
				<p class="text-gray-600">{evaluation.naturalness_feedback}</p>
			</div>

			<!-- Correction -->
			{#if evaluation.corrected_sentence}
				<div class="mb-4 bg-yellow-50 p-4 rounded">
					<h4 class="font-semibold text-yellow-800 mb-2">Suggested Correction</h4>
					<p class="text-lg text-yellow-900">{evaluation.corrected_sentence}</p>
				</div>
			{/if}

			<!-- Encouragement -->
			<div class="text-center pt-4 border-t">
				<p class="text-lg font-medium text-green-700">{evaluation.encouragement}</p>
			</div>
		</div>
	{/if}
</div>
