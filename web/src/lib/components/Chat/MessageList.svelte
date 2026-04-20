<script lang="ts">
  import type { Message } from '../../types/index.js';
  import MessageBubble from './MessageBubble.svelte';

  let { messages }: { messages: Message[] } = $props();

  let container: HTMLDivElement | undefined = $state(undefined);

  $effect(() => {
    // Track messages length to trigger scroll
    const _len = messages.length;
    if (container) {
      // Use tick-like delay to ensure DOM is updated
      requestAnimationFrame(() => {
        if (container) {
          container.scrollTop = container.scrollHeight;
        }
      });
    }
  });
</script>

<div class="message-list" bind:this={container}>
  {#if messages.length === 0}
    <div class="placeholder">Start a conversation...</div>
  {:else}
    {#each messages as message (message.id)}
      <MessageBubble {message} />
    {/each}
  {/if}
</div>

<style>
  .message-list {
    flex: 1;
    overflow-y: auto;
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
    padding: 1rem 0;
  }

  .placeholder {
    flex: 1;
    display: flex;
    align-items: center;
    justify-content: center;
    color: var(--text-secondary);
    font-size: 1rem;
  }
</style>
