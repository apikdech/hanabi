<!-- src/lib/components/ui/ActivityHeatmap.svelte -->
<script lang="ts">
	export let data: { date: string; count: number }[] = [];

	const days = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'];
	const months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
	
	// Generate last 12 weeks of dates
	function generateWeeks(): Date[] {
		const weeks: Date[] = [];
		const today = new Date();
		// Start from 11 weeks ago, aligned to Sunday
		const startDate = new Date(today);
		startDate.setDate(today.getDate() - (11 * 7 + today.getDay()));
		
		for (let i = 0; i < 12; i++) {
			const weekStart = new Date(startDate);
			weekStart.setDate(startDate.getDate() + (i * 7));
			weeks.push(weekStart);
		}
		return weeks;
	}

	function getIntensity(count: number): string {
		if (count === 0) return 'bg-gray-100';
		if (count < 5) return 'bg-green-200';
		if (count < 10) return 'bg-green-300';
		if (count < 20) return 'bg-green-400';
		return 'bg-green-500';
	}

	function getCountForDate(dateStr: string): number {
		const entry = data.find(d => d.date === dateStr);
		return entry ? entry.count : 0;
	}

	function formatDate(date: Date): string {
		return date.toISOString().split('T')[0];
	}

	function getMonthLabel(date: Date): string {
		return months[date.getMonth()];
	}

	function getDayData(weekStart: Date, dayIndex: number): { dateStr: string; count: number } {
		const date = new Date(weekStart);
		date.setDate(weekStart.getDate() + dayIndex);
		const dateStr = formatDate(date);
		const count = getCountForDate(dateStr);
		return { dateStr, count };
	}

	const weeks = generateWeeks();
</script>

<div class="overflow-x-auto">
	<div class="inline-block min-w-full">
		<!-- Month labels -->
		<div class="flex mb-1">
			<div class="w-10"></div> <!-- Spacer for day labels -->
			{#each weeks as weekStart, i}
				{@const month = getMonthLabel(weekStart)}
				{@const prevMonth = i > 0 ? getMonthLabel(weeks[i - 1]) : null}
				{#if month !== prevMonth}
					<div class="w-4 text-xs text-gray-500 flex-shrink-0">{month}</div>
				{:else}
					<div class="w-4 flex-shrink-0"></div>
				{/if}
			{/each}
		</div>
		
		<div class="flex gap-1">
			<!-- Day labels -->
			<div class="flex flex-col gap-1 mr-2">
				{#each days as day, i}
					{#if i % 2 === 1}
						<div class="h-3 text-xs text-gray-500 flex items-center">{day}</div>
					{:else}
						<div class="h-3"></div>
					{/if}
				{/each}
			</div>
			
			<!-- Weeks grid -->
			{#each weeks as weekStart}
				<div class="flex flex-col gap-1">
					{#each [0, 1, 2, 3, 4, 5, 6] as dayIndex}
						{@const dayData = getDayData(weekStart, dayIndex)}
						<div 
							class="w-3 h-3 rounded-sm {getIntensity(dayData.count)} hover:ring-2 hover:ring-gray-400 transition"
							title="{dayData.dateStr}: {dayData.count} reviews"
						></div>
					{/each}
				</div>
			{/each}
		</div>
		
		<!-- Legend -->
		<div class="flex items-center gap-2 mt-3 text-xs text-gray-500">
			<span>Less</span>
			<div class="flex gap-1">
				<div class="w-3 h-3 bg-gray-100 rounded-sm" title="0"></div>
				<div class="w-3 h-3 bg-green-200 rounded-sm" title="1-4"></div>
				<div class="w-3 h-3 bg-green-300 rounded-sm" title="5-9"></div>
				<div class="w-3 h-3 bg-green-400 rounded-sm" title="10-19"></div>
				<div class="w-3 h-3 bg-green-500 rounded-sm" title="20+"></div>
			</div>
			<span>More</span>
		</div>
	</div>
</div>
