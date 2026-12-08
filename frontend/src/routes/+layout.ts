import { browser } from '$app/env';
import { getUserGameResults } from '#lib/api/common.ts';
import { getOrCreateUserId } from '#lib/utils/user-id.ts';
import type { LayoutLoad } from './$types';

// prevents server side rendering
// export const ssr = false;

export const prerender = true;

export const load: LayoutLoad = async ({ fetch }) => {
	if (!browser) {
		return {
			gameResults: {
				daily_slash: false,
				connections: false,
				guess_the_npc: false,
				hangman: false,
				terratrivia: false
			},
			userId: null
		};
	}

	const userId = getOrCreateUserId();
	const gameResults = await getUserGameResults(fetch, userId);

	return { gameResults, userId };
};
