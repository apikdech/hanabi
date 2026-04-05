<script lang="ts">
	import '../app.css';
	import { onMount } from 'svelte';
	import { auth } from '$lib/stores/auth';
	import { page } from '$app/stores';
	import { goto } from '$app/navigation';
	import favicon from '$lib/assets/favicon.svg';

	let { children } = $props();

	onMount(() => {
		auth.init();
	});

	$effect(() => {
		if (!$auth.isAuthenticated && $page.url.pathname !== '/auth/login' && $page.url.pathname !== '/auth/register') {
			goto('/auth/login');
		}
	});
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
</svelte:head>

<div class="min-h-screen bg-gray-50">
	<nav class="bg-blue-600 text-white p-4">
		<div class="container mx-auto flex justify-between items-center">
			<a href="/" class="text-xl font-bold">JLPT PWA</a>
			{#if $auth.isAuthenticated}
				<div class="space-x-4">
					<a href="/quiz/N{$auth.user?.jlpt_level || 5}" class="hover:underline">Quiz</a>
					<a href="/review" class="hover:underline">Review</a>
					<button on:click={() => auth.logout()} class="hover:underline">Logout</button>
				</div>
			{/if}
		</div>
	</nav>
	<main class="container mx-auto p-4">
		{@render children()}
	</main>
</div>
