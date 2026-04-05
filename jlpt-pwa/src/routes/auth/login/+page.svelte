<script lang="ts">
	import { goto } from '$app/navigation';
	import { auth } from '$lib/stores/auth';
	import { apiFetch } from '$lib/api/client';

	let email = '';
	let password = '';
	let error = '';
	let loading = false;

	async function handleSubmit() {
		loading = true;
		error = '';
		
		try {
			const data = await apiFetch('/auth/login', {
				method: 'POST',
				body: JSON.stringify({ email, password })
			});
			
			auth.login(data.user, data.access_token);
			goto('/');
		} catch (e) {
			error = 'Invalid credentials';
		} finally {
			loading = false;
		}
	}
</script>

<div class="max-w-md mx-auto mt-10">
	<h1 class="text-2xl font-bold mb-6">Login</h1>
	
	{#if error}
		<div class="bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded mb-4">
			{error}
		</div>
	{/if}
	
	<form on:submit|preventDefault={handleSubmit} class="space-y-4">
		<div>
			<label class="block text-sm font-medium mb-1">Email</label>
			<input type="email" bind:value={email} required class="w-full px-3 py-2 border rounded" />
		</div>
		
		<div>
			<label class="block text-sm font-medium mb-1">Password</label>
			<input type="password" bind:value={password} required class="w-full px-3 py-2 border rounded" />
		</div>
		
		<button type="submit" disabled={loading} class="w-full bg-blue-600 text-white py-2 rounded hover:bg-blue-700 disabled:opacity-50">
			{loading ? 'Loading...' : 'Login'}
		</button>
	</form>
	
	<p class="mt-4 text-center">
		Don't have an account? <a href="/auth/register" class="text-blue-600">Register</a>
	</p>
</div>
