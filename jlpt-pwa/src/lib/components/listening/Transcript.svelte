<script lang="ts">
	import { createEventDispatcher } from 'svelte';

	interface Line {
		speaker: string;
		jp: string;
		en: string;
	}

	interface Props {
		lines?: Line[];
		activeLine?: number;
		showEnglish?: boolean;
	}

	let { lines = [], activeLine = -1, showEnglish = false }: Props = $props();

	const dispatch = createEventDispatcher();

	function onLineClick(index: number) {
		dispatch('linetap', { index });
	}
</script>

<div class="bg-white border rounded-lg p-4 space-y-2">
	{#each lines as line, index}
		<div 
			class="p-3 rounded cursor-pointer transition {activeLine === index ? 'bg-blue-100' : 'hover:bg-gray-50'}"
			onclick={() => onLineClick(index)}
		>
			<div class="flex items-baseline gap-2">
				<span class="font-semibold text-blue-600 min-w-[2rem]">{line.speaker}</span>
				<span class="text-lg">{line.jp}</span>
			</div>
			{#if showEnglish}
				<div class="text-gray-600 mt-1 text-sm ml-8">{line.en}</div>
			{/if}
		</div>
	{/each}
</div>
