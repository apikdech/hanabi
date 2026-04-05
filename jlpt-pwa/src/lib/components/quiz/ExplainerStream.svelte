<script lang="ts">
	import { onDestroy } from 'svelte';
	import { connectSSE } from '$lib/api/sse';

	interface Props {
		answerId: string;
		visible?: boolean;
	}

	let { answerId, visible = false }: Props = $props();

	let text = $state('');
	let done = $state(false);
	let sseCleanup: (() => void) | null = $state(null);

	$effect(() => {
		if (visible && answerId && !sseCleanup) {
			startStream();
		}
	});

	function startStream() {
		text = '';
		done = false;
		sseCleanup = connectSSE(
			`http://localhost:8080/api/v1/llm/explain?answer_id=${answerId}`,
			(chunk: string) => { text += chunk; },
			() => { done = true; },
			(err) => { text += `\n[Error: ${err}]`; done = true; }
		);
	}

	onDestroy(() => sseCleanup?.());
</script>

{#if visible}
	<div class="mt-4 p-4 bg-blue-50 rounded-lg border border-blue-200" class:opacity-75={!done}>
		<div class="text-sm font-semibold text-blue-800 mb-2">AI Explanation</div>
		<p class="text-gray-700 whitespace-pre-wrap">{text}{#if !done}<span class="animate-pulse">|</span>{/if}</p>
	</div>
{/if}
