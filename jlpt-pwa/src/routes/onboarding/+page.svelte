<!-- src/routes/onboarding/+page.svelte -->
<script lang="ts">
	import { goto } from '$app/navigation';
	import { auth } from '$lib/stores/auth';
	import { onMount } from 'svelte';

	let step = 1;
	let examDate = '';
	let dailyMinutes = 30;
	let weakAreas: string[] = [];
	let loading = false;
	let generatedPlan: any = null;
	let error = '';

	const weakAreaOptions = [
		'Grammar particles (は vs が)',
		'Verb conjugations',
		'Keigo (honorifics)',
		'Kanji readings',
		'Listening comprehension',
		'Reading speed'
	];

	onMount(() => {
		if (!$auth.isAuthenticated) {
			goto('/auth/login');
		}
	});

	function toggleWeakArea(area: string) {
		if (weakAreas.includes(area)) {
			weakAreas = weakAreas.filter(a => a !== area);
		} else {
			weakAreas = [...weakAreas, area];
		}
	}

	async function generatePlan() {
		loading = true;
		error = '';
		
		try {
			const token = localStorage.getItem('access_token');
			const response = await fetch('http://localhost:8080/api/v1/llm/plan', {
				method: 'POST',
				headers: {
					'Content-Type': 'application/json',
					'Authorization': `Bearer ${token}`
				},
				body: JSON.stringify({
					exam_date: examDate,
					weak_areas: weakAreas,
					daily_minutes: dailyMinutes
				})
			});

			if (!response.ok) {
				throw new Error('Failed to generate plan');
			}

			// Handle SSE response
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
						}
					}
				}
			}

			generatedPlan = JSON.parse(content);
			step = 4;
		} catch (e) {
			console.error('Failed to generate plan:', e);
			error = 'Failed to generate study plan. Please try again.';
		} finally {
			loading = false;
		}
	}

	function finishOnboarding() {
		// Mark onboarding as complete and redirect to dashboard
		localStorage.setItem('onboarding_complete', 'true');
		goto('/');
	}

	function goBack() {
		if (step > 1) {
			step--;
		}
	}
</script>

<div class="min-h-screen bg-gray-50 py-10">
	<div class="max-w-lg mx-auto px-4">
		<h1 class="text-2xl font-bold mb-6 text-center">Welcome to JLPT PWA!</h1>
		
		<!-- Progress indicator -->
		<div class="flex mb-8 gap-2">
			{#each [1, 2, 3, 4] as s}
				<div class="flex-1 h-2 rounded-full transition-colors {s <= step ? 'bg-blue-600' : 'bg-gray-200'}"></div>
			{/each}
		</div>

		<!-- Step 1: Exam Date -->
		{#if step === 1}
			<div class="bg-white rounded-lg shadow p-6 space-y-6">
				<div class="text-center">
					<div class="w-16 h-16 bg-blue-100 rounded-full flex items-center justify-center mx-auto mb-4">
						<svg class="w-8 h-8 text-blue-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
							<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />
						</svg>
					</div>
					<h2 class="text-xl font-semibold mb-2">When is your JLPT exam?</h2>
					<p class="text-gray-600">We'll create a personalized study schedule based on your exam date.</p>
				</div>
				
				<div>
					<label class="block text-sm font-medium text-gray-700 mb-2">Exam Date</label>
					<input
						type="date"
						bind:value={examDate}
						min={new Date().toISOString().split('T')[0]}
						class="w-full px-4 py-3 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
					/>
				</div>
				
				<button
					on:click={() => step = 2}
					disabled={!examDate}
					class="w-full bg-blue-600 text-white py-3 rounded-lg hover:bg-blue-700 disabled:opacity-50 disabled:cursor-not-allowed transition"
				>
					Continue
				</button>
			</div>
			
		<!-- Step 2: Study Time -->
		{:else if step === 2}
			<div class="bg-white rounded-lg shadow p-6 space-y-6">
				<div class="text-center">
					<div class="w-16 h-16 bg-green-100 rounded-full flex items-center justify-center mx-auto mb-4">
						<svg class="w-8 h-8 text-green-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
							<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
						</svg>
					</div>
					<h2 class="text-xl font-semibold mb-2">How much time can you study daily?</h2>
					<p class="text-gray-600">Be realistic - consistent small sessions are better than occasional long ones.</p>
				</div>
				
				<div class="py-4">
					<input
						type="range"
						min="10"
						max="120"
						step="5"
						bind:value={dailyMinutes}
						class="w-full h-2 bg-gray-200 rounded-lg appearance-none cursor-pointer accent-blue-600"
					/>
					<div class="flex justify-between text-xs text-gray-500 mt-2">
						<span>10 min</span>
						<span>120 min</span>
					</div>
					<div class="text-center mt-4">
						<span class="text-3xl font-bold text-blue-600">{dailyMinutes}</span>
						<span class="text-gray-600">minutes/day</span>
					</div>
				</div>
				
				<div class="flex gap-3">
					<button
						on:click={goBack}
						class="flex-1 bg-gray-200 text-gray-700 py-3 rounded-lg hover:bg-gray-300 transition"
					>
						Back
					</button>
					<button
						on:click={() => step = 3}
						class="flex-1 bg-blue-600 text-white py-3 rounded-lg hover:bg-blue-700 transition"
					>
						Continue
					</button>
				</div>
			</div>
			
		<!-- Step 3: Weak Areas -->
		{:else if step === 3}
			<div class="bg-white rounded-lg shadow p-6 space-y-6">
				<div class="text-center">
					<div class="w-16 h-16 bg-purple-100 rounded-full flex items-center justify-center mx-auto mb-4">
						<svg class="w-8 h-8 text-purple-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
							<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9.663 17h4.673M12 3v1m6.364 1.636l-.707.707M21 12h-1M4 12H3m3.343-5.657l-.707-.707m2.828 9.9a5 5 0 117.072 0l-.548.547A3.374 3.374 0 0014 18.469V19a2 2 0 11-4 0v-.531c0-.895-.356-1.754-.988-2.386l-.548-.547z" />
						</svg>
					</div>
					<h2 class="text-xl font-semibold mb-2">What are your weak areas?</h2>
					<p class="text-gray-600">Select all that apply. We'll focus your study plan on these areas.</p>
				</div>
				
				<div class="space-y-2">
					{#each weakAreaOptions as area}
						<button
							on:click={() => toggleWeakArea(area)}
							class="w-full p-4 border-2 rounded-lg text-left transition {weakAreas.includes(area) ? 'bg-blue-50 border-blue-500' : 'border-gray-200 hover:border-gray-300 hover:bg-gray-50'}"
						>
							<div class="flex items-center">
								<span class="w-6 h-6 rounded border-2 flex items-center justify-center mr-3 transition {weakAreas.includes(area) ? 'bg-blue-500 border-blue-500' : 'border-gray-300'}">
									{#if weakAreas.includes(area)}
										<svg class="w-4 h-4 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
											<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7" />
										</svg>
									{/if}
								</span>
								<span class="font-medium">{area}</span>
							</div>
						</button>
					{/each}
				</div>
				
				{#if error}
					<div class="bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded">
						{error}
					</div>
				{/if}
				
				<div class="flex gap-3">
					<button
						on:click={goBack}
						class="flex-1 bg-gray-200 text-gray-700 py-3 rounded-lg hover:bg-gray-300 transition"
						disabled={loading}
					>
						Back
					</button>
					<button
						on:click={generatePlan}
						disabled={loading || weakAreas.length === 0}
						class="flex-1 bg-blue-600 text-white py-3 rounded-lg hover:bg-blue-700 disabled:opacity-50 disabled:cursor-not-allowed transition flex items-center justify-center"
					>
						{#if loading}
							<svg class="animate-spin -ml-1 mr-2 h-5 w-5 text-white" fill="none" viewBox="0 0 24 24">
								<circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
								<path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
							</svg>
							Generating...
						{:else}
							Generate Study Plan
						{/if}
					</button>
				</div>
			</div>
			
		<!-- Step 4: Study Plan -->
		{:else if step === 4 && generatedPlan}
			<div class="bg-white rounded-lg shadow p-6 space-y-6">
				<div class="text-center">
					<div class="w-16 h-16 bg-green-100 rounded-full flex items-center justify-center mx-auto mb-4">
						<svg class="w-8 h-8 text-green-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
							<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
						</svg>
					</div>
					<h2 class="text-xl font-semibold mb-2">Your Personalized Study Plan</h2>
					<p class="text-gray-600">Here's your custom study schedule based on your goals.</p>
				</div>
				
				<!-- Overview -->
				<div class="bg-blue-50 border border-blue-200 p-4 rounded-lg">
					<p class="text-blue-900">{generatedPlan.overview}</p>
				</div>
				
				<!-- Weekly Schedule -->
				<div class="space-y-4">
					<h3 class="font-semibold text-gray-900">Weekly Schedule</h3>
					<div class="max-h-96 overflow-y-auto space-y-3">
						{#each generatedPlan.weekly_themes as week}
							<div class="border border-gray-200 rounded-lg p-4 hover:shadow-md transition">
								<div class="flex items-center justify-between mb-2">
									<span class="font-semibold text-blue-600">Week {week.week}</span>
									<span class="text-sm text-gray-500">{week.daily_minutes?.grammar || 10}m grammar / {week.daily_minutes?.vocab || 10}m vocab</span>
								</div>
								<div class="font-medium mb-1">{week.focus}</div>
								<div class="text-sm text-gray-600 mb-2">{week.milestone}</div>
								<div class="flex flex-wrap gap-2 text-xs">
									{#each week.grammar_targets as target}
										<span class="bg-purple-100 text-purple-700 px-2 py-1 rounded">{target}</span>
									{/each}
								</div>
							</div>
						{/each}
					</div>
				</div>
				
				<!-- Exam Week Strategy -->
				{#if generatedPlan.exam_week_strategy}
					<div class="bg-yellow-50 border border-yellow-200 p-4 rounded-lg">
						<h3 class="font-semibold text-yellow-800 mb-2">Final Week Strategy</h3>
						<p class="text-yellow-700">{generatedPlan.exam_week_strategy}</p>
					</div>
				{/if}
				
				<button
					on:click={finishOnboarding}
					class="w-full bg-green-600 text-white py-3 rounded-lg hover:bg-green-700 transition font-semibold"
				>
					Start Studying!
				</button>
			</div>
		{/if}
	</div>
</div>
