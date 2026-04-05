<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { auth } from '$lib/stores/auth';
	import { apiFetch, API_BASE } from '$lib/api/client';
	import AudioPlayer from '$lib/components/listening/AudioPlayer.svelte';
	import Transcript from '$lib/components/listening/Transcript.svelte';
	import ComprehensionQuestion from '$lib/components/listening/ComprehensionQuestion.svelte';

	let exercises: any[] = $state([]);
	let currentExercise: any = $state(null);
	let loading = $state(true);
	let mode: 'practice' | 'exam' = $state('practice');
	let showTranscript = $state(false);
	let currentLine = $state(-1);
	let answered = $state(false);
	let selectedOption: number | null = $state(null);

	onMount(async () => {
		if (!$auth.isAuthenticated) {
			goto('/auth/login');
			return;
		}

		await loadExercises();
	});

	async function loadExercises() {
		try {
			const response = await apiFetch('/listening/exercises?level=4');
			exercises = response;
			if (exercises.length > 0) {
				currentExercise = exercises[0];
			}
		} catch (e) {
			console.error('Failed to load exercises:', e);
		} finally {
			loading = false;
		}
	}

	function handleAnswer(event: CustomEvent) {
		selectedOption = event.detail.index;
		answered = true;
		if (mode === 'practice') {
			showTranscript = true;
		}
	}

	function nextExercise() {
		const currentIndex = exercises.indexOf(currentExercise);
		if (currentIndex < exercises.length - 1) {
			currentExercise = exercises[currentIndex + 1];
			answered = false;
			selectedOption = null;
			showTranscript = false;
		}
	}
</script>

<div class="max-w-4xl mx-auto py-8">
	<h1 class="text-2xl font-bold mb-6">Listening Lab</h1>

	<!-- Mode selector -->
	<div class="flex gap-2 mb-6">
		<button
			onclick={() => mode = 'practice'}
			class="px-4 py-2 rounded cursor-pointer {mode === 'practice' ? 'bg-blue-600 text-white' : 'bg-gray-200'}"
		>
			Practice Mode
		</button>
		<button
			onclick={() => mode = 'exam'}
			class="px-4 py-2 rounded cursor-pointer {mode === 'exam' ? 'bg-blue-600 text-white' : 'bg-gray-200'}"
		>
			Exam Mode
		</button>
	</div>

	{#if loading}
		<div class="text-center py-10">Loading exercises...</div>
	{:else if currentExercise}
		<div class="space-y-6">
			{#if currentExercise.audio_url}
				<AudioPlayer
					audioUrl={API_BASE + currentExercise.audio_url}
					{mode}
				/>
			{/if}

			{#if mode === 'practice'}
				<div class="flex gap-2">
					<button
						onclick={() => showTranscript = !showTranscript}
						class="px-4 py-2 border rounded hover:bg-gray-50 cursor-pointer"
					>
						{showTranscript ? 'Hide' : 'Show'} Transcript
					</button>
				</div>

				{#if showTranscript}
					<Transcript
						lines={currentExercise.script?.lines || []}
						activeLine={currentLine}
						showEnglish={answered}
					/>
				{/if}
			{/if}

			{#if mode === 'exam' && answered}
				<Transcript
					lines={currentExercise.script?.lines || []}
					activeLine={-1}
					showEnglish={true}
				/>
			{/if}

			<ComprehensionQuestion
				question={currentExercise.question}
				disabled={mode === 'exam' && !answered}
				{answered}
				{selectedOption}
				on:answer={handleAnswer}
			/>

			{#if answered}
				<button
					onclick={nextExercise}
					class="w-full bg-green-600 text-white py-3 rounded-lg hover:bg-green-700 cursor-pointer"
				>
					Next Exercise
				</button>
			{/if}
		</div>
	{:else}
		<div class="text-center py-10">
			<p class="text-gray-600">No exercises available yet.</p>
		</div>
	{/if}
</div>
