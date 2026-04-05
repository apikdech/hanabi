<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { auth } from '$lib/stores/auth';
	import { apiFetch, API_BASE, getToken } from '$lib/api/client';
	import SentenceInput from '$lib/components/dojo/SentenceInput.svelte';
	import EvaluationResult from '$lib/components/dojo/EvaluationResult.svelte';
	import type { Evaluation } from '$lib/components/dojo/EvaluationResult.svelte';

	interface GrammarPrompt {
		pattern: string;
		level: number;
		description: string;
	}

	let prompts: GrammarPrompt[] = $state([]);
	let selectedPrompt: GrammarPrompt | null = $state(null);
	let loading = $state(true);
	let evaluation: Evaluation | null = $state(null);
	let evaluating = $state(false);

	onMount(async () => {
		if (!$auth.isAuthenticated) {
			goto('/auth/login');
			return;
		}

		try {
			const response = await apiFetch('/dojo/prompts');
			prompts = response.prompts;
			// Select random prompt matching user's level
			const levelPrompts = prompts.filter(p => p.level <= ($auth.user?.jlpt_level || 5));
			selectedPrompt = levelPrompts[Math.floor(Math.random() * levelPrompts.length)];
		} catch (e) {
			console.error('Failed to load prompts:', e);
		}
	});

	async function handleSubmit(event: CustomEvent) {
		const { sentence } = event.detail;
		evaluating = true;
		evaluation = null;

		try {
			const token = getToken();
			const response = await fetch(`${API_BASE}/dojo/evaluate`, {
				method: 'POST',
				headers: {
					'Content-Type': 'application/json',
					...(token && { 'Authorization': `Bearer ${token}` })
				},
				body: JSON.stringify({
					grammar_pattern: selectedPrompt?.pattern,
					sentence,
					level: $auth.user?.jlpt_level || 5
				})
			});

			const reader = response.body?.getReader();
			const decoder = new TextDecoder();
			let content = '';

			while (reader) {
				const { done, value } = await reader.read();
				if (done) break;

				const chunk = decoder.decode(value);
				const lines = chunk.split('\n');

				for (const line of lines) {
					if (line.startsWith('data: ')) {
						const data = line.slice(6);
						if (data !== '[DONE]') {
							content += data;
							try {
								evaluation = JSON.parse(content);
							} catch (e) {
								// Not complete yet
							}
						}
					}
				}
			}
		} catch (e) {
			console.error('Failed to evaluate:', e);
		} finally {
			evaluating = false;
		}
	}

	function nextPrompt() {
		const levelPrompts = prompts.filter(p => p.level <= ($auth.user?.jlpt_level || 5));
		selectedPrompt = levelPrompts[Math.floor(Math.random() * levelPrompts.length)];
		evaluation = null;
	}
</script>

<div class="max-w-2xl mx-auto py-8">
	<h1 class="text-2xl font-bold mb-2">Sentence Dojo</h1>
	<p class="text-gray-600 mb-8">Practice writing Japanese sentences and get AI feedback</p>

	{#if selectedPrompt}
		<SentenceInput
			grammarPattern={selectedPrompt.pattern}
			on:submit={handleSubmit}
		/>

		<EvaluationResult {evaluation} loading={evaluating} />

		{#if evaluation}
			<button
				onclick={nextPrompt}
				class="mt-6 w-full bg-green-600 text-white py-3 rounded-lg hover:bg-green-700"
			>
				Try Another Pattern
			</button>
		{/if}
	{:else}
		<div class="text-center py-10">Loading...</div>
	{/if}
</div>
