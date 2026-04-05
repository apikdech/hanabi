<!-- src/routes/+page.svelte -->
<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import ActivityHeatmap from '$lib/components/ui/ActivityHeatmap.svelte';
	
	interface User {
		id: string;
		email: string;
		display_name: string;
		jlpt_target: number;
	}
	
	interface DashboardStats {
		streak_days: number;
		total_reviews: number;
		due_count: number;
	}
	
	interface WeaknessItem {
		name: string;
		score: number;
	}
	
	interface WeaknessData {
		level: number;
		top_weaknesses: WeaknessItem[];
	}
	
	let user: User | null = null;
	let loading = true;
	let stats: DashboardStats = {
		streak_days: 0,
		total_reviews: 0,
		due_count: 0
	};
	let activityData: { date: string; count: number }[] = [];
	let weaknessData: WeaknessData | null = null;
	
	// Mock data for heatmap until backend is ready
	const mockActivityData = [
		{ date: '2026-03-25', count: 12 },
		{ date: '2026-03-26', count: 8 },
		{ date: '2026-03-27', count: 0 },
		{ date: '2026-03-28', count: 15 },
		{ date: '2026-03-29', count: 22 },
		{ date: '2026-03-30', count: 5 },
		{ date: '2026-03-31', count: 18 },
		{ date: '2026-04-01', count: 10 },
		{ date: '2026-04-02', count: 0 },
		{ date: '2026-04-03', count: 25 },
		{ date: '2026-04-04', count: 7 },
		{ date: '2026-04-05', count: 14 },
	];
	
	onMount(async () => {
		const token = localStorage.getItem('access_token');
		if (!token) {
			goto('/auth/login');
			return;
		}
		
		try {
			// Load user data from localStorage or API
			const userStr = localStorage.getItem('user');
			if (userStr) {
				user = JSON.parse(userStr);
			}
			
			// Fetch dashboard data
			await loadDashboardData();
		} catch (e) {
			console.error('Failed to load dashboard:', e);
		} finally {
			loading = false;
		}
	});
	
	async function loadDashboardData() {
		try {
			const token = localStorage.getItem('access_token');
			
			// Fetch multiple endpoints in parallel
			const [streakRes, srsRes, heatmapRes, weaknessRes] = await Promise.all([
				fetch('http://localhost:8080/api/v1/progress/streak', {
					headers: { 'Authorization': `Bearer ${token}` }
				}).catch(() => null),
				fetch('http://localhost:8080/api/v1/srs/due?limit=1', {
					headers: { 'Authorization': `Bearer ${token}` }
				}).catch(() => null),
				fetch('http://localhost:8080/api/v1/progress/heatmap', {
					headers: { 'Authorization': `Bearer ${token}` }
				}).catch(() => null),
				fetch(`http://localhost:8080/api/v1/progress/weakness?level=${user?.jlpt_target || 5}`, {
					headers: { 'Authorization': `Bearer ${token}` }
				}).catch(() => null)
			]);
			
			if (streakRes?.ok) {
				const streakData = await streakRes.json();
				stats.streak_days = streakData.streak_days || 0;
				stats.total_reviews = streakData.total_reviews || 0;
			}
			
			if (srsRes?.ok) {
				const srsData = await srsRes.json();
				stats.due_count = srsData.count || 0;
			}
			
			if (heatmapRes?.ok) {
				const heatmapData = await heatmapRes.json();
				activityData = heatmapData.data || [];
			} else {
				// Use mock data if endpoint not available yet
				activityData = mockActivityData;
			}
			
			if (weaknessRes?.ok) {
				weaknessData = await weaknessRes.json();
			} else {
				// Mock weakness data
				weaknessData = {
					level: user?.jlpt_target || 5,
					top_weaknesses: [
						{ name: 'Grammar particles', score: 0.75 },
						{ name: 'Verb conjugations', score: 0.62 },
						{ name: 'Kanji readings', score: 0.48 },
						{ name: 'Keigo', score: 0.35 },
						{ name: 'Listening', score: 0.28 }
					]
				};
			}
		} catch (e) {
			console.error('Error loading dashboard data:', e);
			// Fallback to mock data
			activityData = mockActivityData;
			weaknessData = {
				level: user?.jlpt_target || 5,
				top_weaknesses: [
					{ name: 'Grammar particles', score: 0.75 },
					{ name: 'Verb conjugations', score: 0.62 },
					{ name: 'Kanji readings', score: 0.48 },
					{ name: 'Keigo', score: 0.35 },
					{ name: 'Listening', score: 0.28 }
				]
			};
		}
	}
	
	function startReview() {
		goto('/review');
	}
	
	function startQuiz() {
		const level = user?.jlpt_target || 5;
		goto(`/quiz/N${level}`);
	}
	
	function viewStudyPlan() {
		goto('/plan');
	}
</script>

<div class="min-h-screen bg-gray-50">
	<div class="max-w-6xl mx-auto px-4 py-8">
		{#if loading}
			<div class="text-center py-20">
				<div class="animate-spin h-12 w-12 border-4 border-blue-600 border-t-transparent rounded-full mx-auto"></div>
			</div>
		{:else}
			<!-- Header -->
			<div class="mb-8">
				<h1 class="text-3xl font-bold text-gray-900">
					Welcome back{user?.display_name ? `, ${user.display_name}` : ''}!
				</h1>
				<p class="text-gray-600 mt-2">
					Target Level: N{user?.jlpt_target || 5}
				</p>
			</div>
			
			<!-- Stats Cards -->
			<div class="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8">
				<!-- Streak -->
				<div class="bg-white rounded-lg shadow p-6">
					<div class="flex items-center">
						<div class="w-12 h-12 bg-orange-100 rounded-full flex items-center justify-center mr-4">
							<svg class="w-6 h-6 text-orange-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
								<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17.657 18.657A8 8 0 016.343 7.343S7 9 9 10c0-2 .5-5 2.986-7C14 5 16.09 5.777 17.656 7.343A7.975 7.975 0 0120 13a7.975 7.975 0 01-2.343 5.657z" />
							</svg>
						</div>
						<div>
							<div class="text-2xl font-bold">{stats.streak_days}</div>
							<div class="text-sm text-gray-600">Day Streak</div>
						</div>
					</div>
				</div>
				
				<!-- Due Reviews -->
				<div class="bg-white rounded-lg shadow p-6">
					<div class="flex items-center">
						<div class="w-12 h-12 bg-blue-100 rounded-full flex items-center justify-center mr-4">
							<svg class="w-6 h-6 text-blue-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
								<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 6.253v13m0-13C10.832 5.477 9.246 5 7.5 5S4.168 5.477 3 6.253v13C4.168 18.477 5.754 18 7.5 18s3.332.477 4.5 1.253m0-13C13.168 5.477 14.754 5 16.5 5c1.747 0 3.332.477 4.5 1.253v13C19.832 18.477 18.247 18 16.5 18c-1.746 0-3.332.477-4.5 1.253" />
							</svg>
						</div>
						<div>
							<div class="text-2xl font-bold">{stats.due_count}</div>
							<div class="text-sm text-gray-600">Reviews Due</div>
						</div>
					</div>
				</div>
				
				<!-- Total Reviews -->
				<div class="bg-white rounded-lg shadow p-6">
					<div class="flex items-center">
						<div class="w-12 h-12 bg-green-100 rounded-full flex items-center justify-center mr-4">
							<svg class="w-6 h-6 text-green-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
								<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
							</svg>
						</div>
						<div>
							<div class="text-2xl font-bold">{stats.total_reviews}</div>
							<div class="text-sm text-gray-600">Total Reviews</div>
						</div>
					</div>
				</div>
			</div>
			
			<!-- Action Buttons -->
			<div class="flex gap-4 mb-8">
				<button
					on:click={startReview}
					disabled={stats.due_count === 0}
					class="flex-1 bg-blue-600 text-white py-4 rounded-lg font-semibold hover:bg-blue-700 disabled:opacity-50 disabled:cursor-not-allowed transition"
				>
					{stats.due_count > 0 ? `Review ${stats.due_count} Cards` : 'No Cards Due'}
				</button>
				<button
					on:click={startQuiz}
					class="flex-1 bg-green-600 text-white py-4 rounded-lg font-semibold hover:bg-green-700 transition"
				>
					Start Quiz
				</button>
				<button
					on:click={viewStudyPlan}
					class="flex-1 bg-purple-600 text-white py-4 rounded-lg font-semibold hover:bg-purple-700 transition"
				>
					Study Plan
				</button>
			</div>
			
			<!-- Heatmap and Weakness Section -->
			<div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
				<!-- Activity Heatmap -->
				<div class="bg-white rounded-lg shadow p-6">
					<h3 class="font-semibold text-gray-900 mb-4">Activity Heatmap</h3>
					<ActivityHeatmap data={activityData} />
				</div>
				
				<!-- Weakness Bars -->
				<div class="bg-white rounded-lg shadow p-6">
					<div class="flex justify-between items-center mb-4">
						<h3 class="font-semibold text-gray-900">Top Weak Areas</h3>
						<span class="text-sm text-gray-500">Level N{weaknessData?.level || 5}</span>
					</div>
					{#if weaknessData && weaknessData.top_weaknesses.length > 0}
						<div class="space-y-4">
							{#each weaknessData.top_weaknesses.slice(0, 5) as item}
								<div class="flex items-center gap-4">
									<span class="text-sm text-gray-700 w-32 truncate">{item.name}</span>
									<div class="flex-1">
										<div class="w-full h-3 bg-gray-200 rounded-full overflow-hidden">
											<div 
												class="h-full bg-gradient-to-r from-yellow-500 to-red-500 rounded-full transition-all"
												style="width: {Math.min(item.score * 100, 100)}%"
											></div>
										</div>
									</div>
									<span class="text-sm text-gray-500 w-12 text-right">{Math.round(item.score * 100)}%</span>
								</div>
							{/each}
						</div>
					{:else}
						<p class="text-gray-500 text-center py-4">No weakness data available yet. Take some quizzes!</p>
					{/if}
					
					<div class="mt-4 text-sm text-gray-600">
						<p>Study more to improve these areas!</p>
					</div>
				</div>
			</div>
		{/if}
	</div>
</div>
