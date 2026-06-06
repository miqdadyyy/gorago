<script lang="ts">
  import type { Message } from '../../types/index.js';
  import { parseMarkdown } from '../../utils/markdown.js';
  import SourceTag from './SourceTag.svelte';

  let { message }: { message: Message } = $props();

  let isUser = $derived(message.role === 'user');
  let hasSources = $derived(!message.streaming && message.sources && message.sources.length > 0);
  let htmlContent = $derived(parseMarkdown(message.content));
  let isSearching = $derived(message.streaming && message.streamingPhase === 'searching');
  let isStreaming = $derived(message.streaming ?? false);
</script>

<div class="bubble-row" class:user={isUser} class:assistant={!isUser}>
  <div class="bubble" class:user-bubble={isUser} class:assistant-bubble={!isUser}>
    {#if isSearching}
      <div class="streaming-status">
        <span class="dot-pulse"></span>
        Searching documents...
      </div>
    {/if}
    {#if message.content}
      <div class="content">{@html htmlContent}{#if isStreaming && !isSearching}<span class="cursor">▊</span>{/if}</div>
    {/if}
    {#if hasSources && message.sources}
      <div class="sources">
        {#each message.sources as source, i (source.documentUrl + '-' + source.pageNumber + '-' + i)}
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
    font-size: 0.9375rem;
    line-height: 1.5;
    color: var(--text-primary);
  }

  .content :global(p) {
    margin: 0 0 0.5em;
  }

  .content :global(p:last-child) {
    margin-bottom: 0;
  }

  .content :global(ul),
  .content :global(ol) {
    margin: 0.25em 0;
    padding-left: 1.5em;
  }

  .content :global(li) {
    margin-bottom: 0.15em;
  }

  .content :global(code) {
    background: rgba(0, 0, 0, 0.15);
    padding: 0.1em 0.35em;
    border-radius: 3px;
    font-size: 0.85em;
  }

  .content :global(pre) {
    background: rgba(0, 0, 0, 0.15);
    padding: 0.75em;
    border-radius: 6px;
    overflow-x: auto;
    margin: 0.5em 0;
  }

  .content :global(pre code) {
    background: none;
    padding: 0;
  }

  .content :global(strong) {
    font-weight: 600;
  }

  .content :global(blockquote) {
    border-left: 3px solid var(--accent);
    margin: 0.5em 0;
    padding: 0.25em 0.75em;
    color: var(--text-secondary);
  }

  .content :global(h1),
  .content :global(h2),
  .content :global(h3),
  .content :global(h4) {
    margin: 0.5em 0 0.25em;
    line-height: 1.3;
  }

  .sources {
    display: flex;
    flex-wrap: wrap;
    gap: 0.375rem;
    margin-top: 0.5rem;
  }

  .streaming-status {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    font-size: 0.8125rem;
    color: var(--text-secondary);
    padding-bottom: 0.25rem;
  }

  .cursor {
    animation: blink 1s step-end infinite;
    color: var(--text-secondary);
    font-weight: 300;
  }

  @keyframes blink {
    50% { opacity: 0; }
  }

  .dot-pulse {
    display: inline-block;
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: var(--accent);
    animation: pulse 1.4s ease-in-out infinite;
  }

  @keyframes pulse {
    0%, 80%, 100% { opacity: 0.3; transform: scale(0.8); }
    40% { opacity: 1; transform: scale(1); }
  }
</style>
