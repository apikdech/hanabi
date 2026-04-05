<script lang="ts">
	import { onMount, onDestroy } from 'svelte';

	interface Props {
		audioUrl: string;
		speed?: number;
		mode?: 'practice' | 'exam';
	}

	let { audioUrl, speed = 1.0, mode = 'practice' }: Props = $props();

	let audio: HTMLAudioElement | null = $state(null);
	let isPlaying = $state(false);
	let currentTime = $state(0);
	let duration = $state(0);
	let playCount = $state(0);

	onMount(() => {
		audio = new Audio(audioUrl);
		audio.addEventListener('loadedmetadata', () => {
			duration = audio?.duration || 0;
		});
		audio.addEventListener('timeupdate', () => {
			currentTime = audio?.currentTime || 0;
		});
		audio.addEventListener('ended', () => {
			isPlaying = false;
			playCount++;
		});
		audio.playbackRate = speed;
	});

	onDestroy(() => {
		if (audio) {
			audio.pause();
			audio.src = '';
		}
	});

	function togglePlay() {
		if (!audio) return;
		if (isPlaying) {
			audio.pause();
		} else {
			audio.play();
		}
		isPlaying = !isPlaying;
	}

	function setSpeed(newSpeed: number) {
		speed = newSpeed;
		if (audio) {
			audio.playbackRate = speed;
		}
	}

	$effect(() => {
		if (audio && speed !== audio.playbackRate) {
			audio.playbackRate = speed;
		}
	});
</script>

<div class="bg-gray-900 text-white p-6 rounded-lg">
	<div class="flex items-center gap-4 mb-4">
		<button
			onclick={togglePlay}
			class="w-12 h-12 bg-blue-600 rounded-full flex items-center justify-center hover:bg-blue-700 cursor-pointer"
		>
			{#if isPlaying}
				<svg class="w-6 h-6" fill="currentColor" viewBox="0 0 24 24">
					<path d="M6 4h4v16H6V4zm8 0h4v16h-4V4z"/>
				</svg>
			{:else}
				<svg class="w-6 h-6" fill="currentColor" viewBox="0 0 24 24">
					<path d="M8 5v14l11-7z"/>
				</svg>
			{/if}
		</button>

		<div class="flex-1">
			<div class="h-2 bg-gray-700 rounded-full overflow-hidden">
				<div 
					class="h-full bg-blue-500 transition-all"
					style="width: {(currentTime / (duration || 1)) * 100}%"
				></div>
			</div>
			<div class="flex justify-between text-sm mt-1 text-gray-400">
				<span>{Math.floor(currentTime)}s</span>
				<span>{Math.floor(duration)}s</span>
			</div>
		</div>
	</div>

	{#if mode === 'practice'}
		<div class="flex gap-2 justify-center">
			{#each [0.75, 1.0, 1.25] as s}
				<button
					onclick={() => setSpeed(s)}
					class="px-3 py-1 rounded {speed === s ? 'bg-blue-600' : 'bg-gray-700'} text-sm cursor-pointer"
				>
					{s}x
				</button>
			{/each}
		</div>
	{/if}

	{#if mode === 'exam'}
		<div class="text-center text-sm text-gray-400">
			Plays: {playCount}/2
		</div>
	{/if}
</div>
