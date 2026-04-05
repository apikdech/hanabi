<script lang="ts">
	import '../app.css';
	import favicon from '$lib/assets/favicon.svg';

	let { children } = $props();
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
</svelte:head>

<div class="min-h-screen bg-gray-50">
	<nav class="bg-blue-600 text-white p-4">
		<div class="container mx-auto flex justify-between items-center">
			<a href="/" class="text-xl font-bold">JLPT PWA</a>
			<div class="space-x-4">
				<a href="/quiz/N5" class="hover:underline">Quiz</a>
				<a href="/review" class="hover:underline">Review</a>
			</div>
		</div>
	</nav>
	
	<main class="container mx-auto p-4">
		{@render children()}
	</main>
</div>
