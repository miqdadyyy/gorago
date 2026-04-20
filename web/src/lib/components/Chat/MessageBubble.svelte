<script lang="ts">
  import type { Message } from '../../types/index.js';
  import SourceTag from './SourceTag.svelte';

  let { message }: { message: Message } = $props();

  let isUser = $derived(message.role === 'user');
  let hasSources = $derived(message.sources && message.sources.length > 0);
</script>

<div class="bubble-row" class:user={isUser} class:assistant={!isUser}>
  <div class="bubble" class:user-bubble={isUser} class:assistant-bubble={!isUser}>
    <p class="content">{message.content}</p>
    {#if hasSources && message.sources}
      <div class="sources">
        {#each message.sources as source, i (source.documentId + '-' + source.page + '-' + i)}
          <SourceTag {source} />
        {/each}
      </div>
    {/if}
  </div>
</div>

<style>
  .bubble-row {
    display: flex;
    padding: 0.25rem 1rem;
  }

  .bubble-row.user {
    justify-content: flex-end;
  }

  .bubble-row.assistant {
    justify-content: flex-start;
  }

  .bubble {
    max-width: 70%;
    padding: 0.75rem 1rem;
    border-radius: 1rem;
    word-wrap: break-word;
  }

  .user-bubble {
    background: var(--user-bubble);
    border-bottom-right-radius: 0.25rem;
  }

  .assistant-bubble {
    background: var(--assistant-bubble);
    border-bottom-left-radius: 0.25rem;
  }

  .content {
    margin: 0;
    font-size: 0.9375rem;
    line-height: 1.5;
    color: var(--text-primary);
  }

  .sources {
    display: flex;
    flex-wrap: wrap;
    gap: 0.375rem;
    margin-top: 0.5rem;
  }
</style>
