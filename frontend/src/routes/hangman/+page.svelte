<script lang="ts">
	import { fly, slide } from 'svelte/transition';
	import Guide from './components/Guide.svelte';
	import Keyboard from './components/Keyboard.svelte';
	import WinningCard from './components/WinningCard.svelte';
	import { cubicInOut } from 'svelte/easing';
	import type { PageData } from './$types';
	import { checkEnemyGuess } from '#lib/api/hangman.ts';
	import type { HangmanGuess } from '#lib/types/hangman.ts';
	import { session } from '#lib/store/session.svelte.ts';
	import { page } from '$app/state';

	let { data }: { data: PageData } = $props();

	let attempts: number = $state(6);
	let finished: boolean = $state(false);
	let guesses: HangmanGuess[] = $state([]);
	let phrase: string[] = $state([]);

	let pageLoading: boolean = $state(true);
	$effect(() => {
		// Initialize data once pre-fetch is finished
		if (data.gameContext) {
			attempts = data.gameContext.attempts;
			finished = data.gameContext.finished;
			guesses = data.gameContext.guesses;
			phrase = data.gameContext.phrase;

			pageLoading = false;
		}
	});

	// Audio to play after guess
	let audio = $state<HTMLAudioElement>();

	// Split into words for better wrapping
	let phraseWords = $derived.by(() => {
		const enemyString = phrase.join('');
		return enemyString.split(' ').map((word) => word.split(''));
	});

	let loading: boolean = $state(false);
	async function onKeyPressed(letter: string) {
		loading = true;
		let res;

		try {
			res = await checkEnemyGuess(page.data.userId, letter);
		} catch (e) {
			alert('Games have refreshed! Refresh the page to start guessing.');

			// TODO: handle error here
			console.error(e);
			return;
		}

		phrase = res.phrase;
		guesses = [res.guess, ...guesses];
		attempts = res.attempts;
		finished = res.finished;

		if (finished) {
			session.hangmanStatus = true;
		}

		if (attempts <= 0) {
			audio?.play();
		}

		loading = false;
	}

	// Effect for updating the background with fade
	let failed: boolean = $derived(attempts <= 0);
</script>

<div
	class="bg-fade"
	style:opacity={failed ? 1 : 0}
	style:background-image={failed ? "url('/page-backgrounds/Underworld.png')" : 'none'}
></div>

{#if !pageLoading}
	<div in:fly={{ y: 20, duration: 400 }}>
		{#if !finished}
			<div class="title-box" out:slide={{ duration: 700, easing: cubicInOut }}>
				<h2>Hangman</h2>
				<p>Guess letters one by one to figure out the enemy before hanging the Guide!</p>
			</div>
		{:else}
			<div style="margin-bottom: {attempts === 0 ? '15px' : '-20px'}">
				<span class="color-cycle">Hangman Results</span>
			</div>
		{/if}

		<Guide {attempts} />

		{#if finished}
			<WinningCard {attempts} />
		{/if}

		<div class="phrase-container">
			{#each phraseWords as word, i (i)}
				<div class="word">
					{#each word as letter, i (i)}
						<span>{letter}</span>
					{/each}
				</div>
			{/each}
		</div>

		{#if !finished}
			<Keyboard {onKeyPressed} {guesses} disabled={loading} />
		{/if}
	</div>
{:else}
	<p>Loading...</p>
{/if}

<!-- Audio that only plays after final guess is made -->
<audio bind:this={audio} src="/hangman/GuideDeath.mp3"></audio>

<style>
	.bg-fade {
		position: fixed;
		inset: 0;
		background-size: cover;
		background-position: center;
		transition: opacity 0.5s ease;
		z-index: -1;
		pointer-events: none;
	}

	.title-box {
		background-color: var(--color-backgroundblue);
		width: fit-content;
		text-align: center;
		margin: auto;
		margin-top: 20px;
		padding: 0 15px;

		border-radius: 15px;
		border: thin solid black;
	}

	.title-box h2 {
		background-color: var(--color-lightblue);
		width: fit-content;
		margin: auto;
		margin-top: -30px;
		margin-bottom: 10px;
		padding: 10px 20px;

		border-radius: 15px;
		border: 2px solid black;
	}

	.phrase-container {
		background-color: var(--color-backgroundblue);
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		gap: 20px;
		padding: 20px 25px;
		margin: 20px auto;
		width: fit-content;

		border-radius: 15px;
		border: 2px solid black;
		font-size: 25px;
	}

	.word {
		display: flex;
		gap: 5px;
		white-space: nowrap;
	}
</style>
