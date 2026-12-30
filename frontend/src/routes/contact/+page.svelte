<script lang="ts">
	import { fly } from "svelte/transition";

	let status = $state<'idle' | 'sending' | 'sent' | 'error'>('idle');

	const MAX_LENGTH = 500;
	const FEW_REMAINING_LENGTH = 100;
	const NONE_REMAINING_LENGTH = 20;
	let message = $state('');
	let remainingLetters = $derived(MAX_LENGTH - message.length);

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		if (status === 'sending') return;

		console.log('Success');
	}
</script>

<section class="container" in:fly={{ x: 80, duration: 500 }}>
	<div class="info-box">
		<div class="title">
			<span>Contact</span>
		</div>

		<ul class="list">
			<li>Found a bug <img src="/emojis/Bug.png" alt="" class="emoji-icons" /> ? </li>
			<li>Have a suggestion <img src="/emojis/Suggestion.png" alt="" class="emoji-icons" /> ? </li>
			<li>Or you want to say hi <img src="/emojis/Heart.png" alt="" class="emoji-icons" /> ?</li>
		</ul>

		<hr />

		<p>
			Fill in your message in the form and I'll be happy to look into it. If you'd like a
			response to an issue or a question, feel free to add your email. I can't promise an 
			immediate response, but I will get to it as soon as I can.
		</p>

		<p>
			If you want to send screenshots of a bug, or want consistent updates on a fix, 
			I recommend that you create an issue on 
			<a 
				class="link"
				href="https://github.com/BradyDriebergen/Terrariadle_2.0" 
				target="_blank" 
				rel="noopener noreferrer"
			>GitHub</a>.
			I am a lot more consistent with progress updates and follow up questions on this site.
		</p>

		<p>
			Emails are not kept or sold. This project stores emails in a secure database until I get the
			chance to view them. After I view a message, the emails are deleted from this database.
			Emails are optional in this request form and not required for me to recieve your message.
		</p>

		<hr />
	</div>

	<form onsubmit={handleSubmit}>
		<label class="form-item">
			Email (optional)
			<input name="email" type="email" placeholder="example@gmail.com" maxlength="254" />
		</label>

		<label class="form-item">
			Message
			<textarea 
				name="message" 
				maxlength={MAX_LENGTH} 
				bind:value={message} 
				required
				placeholder="enter your message here"
			></textarea>
		</label>
		<small 
			class="letter-count" 
			class:few-remaining={remainingLetters < FEW_REMAINING_LENGTH}
			class:none-remaining={remainingLetters < NONE_REMAINING_LENGTH}
		>
			{remainingLetters}
		</small>

		<button class="form-button" disabled={status === 'sending'}>
			{status === 'sending' ? 'Sending...' : 'Send'}
		</button>

		<p aria-live="polite">
			{#if status === 'sent'}Thanks, message sent!{/if}
			{#if status === 'error'}Something went wrong. Please try again.{/if}
		</p>
	</form>
</section>

<style>
	.container {
		display: flex;
		flex-direction: column;
		justify-content: center;
		background-color: var(--color-backgroundblue);
		border-radius: 15px;
		border: 2px solid black;
		width: fit-content;
		margin: 40px auto 0 auto;
		max-width: 600px;
	}

	.info-box {
		padding: 0 40px;
	}

	.title {
		background-color: var(--color-lightblue);
		width: fit-content;
		margin: auto;
		margin-top: -25px;
		margin-bottom: 20px;
		padding: 10px 20px;

		border-radius: 15px;
		border: 2px solid black;
	}

	.title span {
		font-size: 25px;
	}

	.list {
		list-style-type: none;
		margin: 0;
		padding: 0;
		font-size: 22px;
	}

	.emoji-icons {
		max-width: 15px;
		max-height: 15px;
		width: 15px;
		height: 15px;
		object-fit: contain;
	}
	
	.info-box p {
		font-size: 17px;
	}

	.link {
		color: rgb(111, 255, 255);
	}

	.link:hover {
		color: yellow;
	}

	form {
		display: flex;
		flex-direction: column;
		justify-content: center;
		align-items: flex-start;
		margin: 20px auto 0 auto;
		max-width: 500px;
		gap: 20px;
	}

	.form-item {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: 5px;
	}

	.form-item input {
		padding: 10px;
		text-align: left;
		background-color: var(--color-button);
		border-radius: 15px;
		border: 2px solid black;
		width: 250px;
		text-indent: 3px; 
		font-size: 16px;
	}

	.form-item textarea {
		padding: 10px;
		text-align: left;
		background-color: var(--color-button);
		border-radius: 15px;
		border: 2px solid black;
		resize: none;
		width: 400px;
		height: 150px;
	}

	.letter-count {
		align-self: flex-end;
		margin-top: -10px;
		margin-right: 10px;
	}
	.few-remaining {
		color: var(--color-yellow);
	}
	.none-remaining {
		color: var(--color-red);
	}

	.form-button {
		background-color: var(--color-button);
		border-radius: 8px;
		border: 2px solid black;
		padding: 10px 15px;
		font-size: 18px;
		margin-top: -10px;
		transition: background-color 0.1s ease;
	}

	.form-button:hover {
		background-color: var(--color-lightblue);
		cursor: pointer;
	}

	@media (max-width: 700px) {
		.container {
			width: 90%;
			margin-top: -30px;
		}

		form {
			width: 90%;
			margin-bottom: -35px;
		}

		.form-item {
			width: 92%;
		}

		.form-item input {
			width: 100%;
		}

		.form-item textarea {
			width: 100%;
		}
	}
</style>
