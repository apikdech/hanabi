<script lang="ts">
	import { onMount } from 'svelte';
	import { auth } from '$lib/stores/auth';
	import { apiFetch } from '$lib/api/client';
	import { goto } from '$app/navigation';

	let stats = $state({ streak: 0, accuracy: 0, due_count: 0 });
	let loading = $state(true);

	onMount(async () => {
		if (!$auth.isAuthenticated) {
			goto('/auth/login');
			return;
		}
		await loadStats();
	});

	async function loadStats() {
		try {
			const srs = await apiFetch('/srs/due?limit=1');
			stats.due_count = srs.count;
		} catch (e) {
			console.error('Failed to load stats:', e);
		} finally {
			loading = false;
		}
	}

	function startQuiz(level: number) {
		goto(`/quiz/N${level}`);
	}
</script>

<div class="max-w-4xl mx-auto">
	<h1 class="text-3xl font-bold mb-6">Welcome, {$auth.user?.display_name || 'Student'}!</h1>
	
	{#if loading}
		<div class="text-center py-10">Loading...</div>
	{:else}
		<div class="grid grid-cols-1 md:grid-cols-3 gap-4 mb-8">
			<div class="bg-white rounded-lg shadow p-6">
				<div class="text-sm text-gray-500">Current Streak</div>
				<div class="text-3xl font-bold text-orange-500">{stats.streak} days</div>
			</div>
			<div class="bg-white rounded-lg shadow p-6">
				<div class="text-sm text-gray-500">Accuracy</div>
				<div class="text-3xl font-bold text-green-500">{stats.accuracy}%</div>
			</div>
			<div class="bg-white rounded-lg shadow p-6">
				<div class="text-sm text-gray-500">Due for Review</div>
				<div class="text-3xl font-bold text-blue-500">{stats.due_count}</div>
			</div>
		</div>

		<div class="grid grid-cols-1 md:grid-cols-2 gap-4 mb-8">
			{#if stats.due_count > 0}
				<a href="/review" class="bg-blue-600 text-white p-6 rounded-lg hover:bg-blue-700">
					<h3 class="text-xl font-semibold">Review Due Cards</h3>
					<p class="text-blue-100">{stats.due_count} cards waiting</p>
				</a>
			{/if}
			<button on:click={() => startQuiz($auth.user?.jlpt_level || 5)} class="bg-green-600 text-white p-6 rounded-lg hover:bg-green-700 text-left">
				<h3 class="text-xl font-semibold">Start Quiz</h3>
				<p class="text-green-100">Practice N{$auth.user?.jlpt_level || 5} questions</p>
			</button>
		</div>

		<h2 class="text-xl font-semibold mb-4">Practice by Level</h2>
		<div class="grid grid-cols-2 md:grid-cols-5 gap-3">
			{#each [5, 4, 3, 2, 1] as level}
				<button on:click={() => startQuiz(level)} class="p-4 border rounded-lg hover:bg-gray-50" class:border-blue-500={level === $auth.user?.jlpt_level} class:bg-blue-50={level === $auth.user?.jlpt_level}>
					<div class="font-semibold">N{level}</div>
				</button>
			{/each}
		</div>
	{/if}
</div>
