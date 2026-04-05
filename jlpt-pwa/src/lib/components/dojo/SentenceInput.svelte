<script lang="ts">
	import { createEventDispatcher } from 'svelte';

	interface Props {
		grammarPattern: string;
	}

	let { grammarPattern }: Props = $props();
	
	let sentence = $state('');
	const dispatch = createEventDispatcher();

	function submit() {
		if (sentence.trim()) {
			dispatch('submit', { sentence: sentence.trim() });
		}
	}

	function handleKeydown(e: KeyboardEvent) {
		if (e.key === 'Enter' && (e.metaKey || e.ctrlKey)) {
			submit();
		}
	}
</script>

<div class="space-y-4">
	<div class="bg-blue-50 p-4 rounded-lg">
		<div class="text-sm text-blue-600 mb-1">Practice this pattern:</div>
		<div class="text-2xl font-bold text-blue-900">{grammarPattern}</div>
	</div>

	<div>
		<label class="block text-sm font-medium text-gray-700 mb-2">
			Write a sentence using this pattern:
		</label>
		<textarea
			bind:value={sentence}
			onkeydown={handleKeydown}
			placeholder="Type your Japanese sentence here..."
			class="w-full h-32 px-4 py-3 border rounded-lg resize-none focus:ring-2 focus:ring-blue-500 focus:border-transparent"
		></textarea>
		<div class="text-sm text-gray-500 mt-1">
			Press Cmd/Ctrl + Enter to submit
		</div>
	</div>

	<button
		onclick={submit}
		disabled={!sentence.trim()}
		class="w-full bg-blue-600 text-white py-3 rounded-lg hover:bg-blue-700 disabled:opacity-50 disabled:cursor-not-allowed"
	>
		Submit for Evaluation
	</button>
</div>
