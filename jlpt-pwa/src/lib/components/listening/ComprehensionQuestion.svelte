<script lang="ts">
	import { createEventDispatcher } from 'svelte';

	interface Option {
		text: string;
		is_correct: boolean;
	}

	interface Question {
		jp: string;
		en: string;
		options: Option[];
	}

	interface Props {
		question: Question;
		disabled?: boolean;
		answered?: boolean;
		selectedOption?: number | null;
	}

	let { question, disabled = false, answered = false, selectedOption = null }: Props = $props();

	const dispatch = createEventDispatcher();

	function selectOption(index: number) {
		if (disabled || answered) return;
		dispatch('answer', { index });
	}
</script>

<div class="bg-white border rounded-lg p-6">
	<div class="mb-6">
		<div class="text-lg font-medium mb-2">{question.jp}</div>
		<div class="text-gray-600">{question.en}</div>
	</div>

	<div class="space-y-3">
		{#each question.options as option, index}
			<button
				onclick={() => selectOption(index)}
				disabled={disabled || answered}
				class="w-full p-4 text-left border rounded-lg transition cursor-pointer {answered && option.is_correct ? 'bg-green-100 border-green-500' : ''} {answered && selectedOption === index && !option.is_correct ? 'bg-red-100 border-red-500' : ''} {!answered ? 'hover:bg-gray-50' : ''}"
			>
				<span class="font-semibold mr-2">{String.fromCharCode(65 + index)}.</span>
				{option.text}
			</button>
		{/each}
	</div>
</div>
