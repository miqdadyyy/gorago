<script lang="ts">
  import { spaces } from '../../stores/spaces.svelte';
  import { conversations } from '../../stores/conversations.svelte';
  import { ui, setActiveConversation } from '../../stores/ui.svelte';

  let { spaceId }: { spaceId: number } = $props();

  let space = $derived(spaces.getSpace(spaceId));
  let spaceConversations = $derived(conversations.getConversationsForSpace(spaceId));

  async function handleNewChat() {
    const conv = await conversations.createConversation(spaceId);
    if (conv) setActiveConversation(conv.id);
  }

  async function handleSelectConversation(id: number) {
    setActiveConversation(id);
    await conversations.fetchConversationDetail(id);
  }
</script>

<aside class="sidebar">
  <a href="#/" class="back-button">&larr; Spaces</a>

  {#if space}
    <h2 class="space-name">{space.name}</h2>
  {/if}

  <button class="new-chat-btn" onclick={handleNewChat}>+ New Chat</button>

  <div class="conversation-list">
    {#if spaceConversations.length === 0}
      <p class="no-conversations">No conversations</p>
    {:else}
      {#each spaceConversations as conv (conv.id)}
        <button
          class="conversation-item"
          class:active={ui.activeConversationId === conv.id}
          onclick={() => handleSelectConversation(conv.id)}
        >
          <span class="conversation-title">{conv.title}</span>
        </button>
      {/each}
    {/if}
  </div>
</aside>

<style>
  .sidebar {
    width: 250px;
    min-width: 250px;
    height: 100%;
    display: flex;
    flex-direction: column;
    background: var(--bg-secondary);
    border-right: 1px solid var(--border);
    padding: 1rem;
    gap: 0.75rem;
  }

  .back-button {
    color: var(--text-secondary);
    font-size: 0.875rem;
    text-decoration: none;
    display: inline-flex;
    align-items: center;
    gap: 0.25rem;
  }

  .back-button:hover {
    color: var(--accent);
  }

  .space-name {
    font-size: 1.1rem;
    font-weight: 600;
    color: var(--text-primary);
    margin: 0;
  }

  .new-chat-btn {
    width: 100%;
    padding: 0.5rem 1rem;
    border: 1px solid var(--border);
    border-radius: 0.5rem;
    background: var(--bg-tertiary);
    color: var(--text-primary);
    font-size: 0.875rem;
    cursor: pointer;
    transition: background 0.15s;
  }

  .new-chat-btn:hover {
    background: var(--hover);
  }

  .conversation-list {
    flex: 1;
    overflow-y: auto;
    display: flex;
    flex-direction: column;
    gap: 0.25rem;
  }

  .conversation-item {
    width: 100%;
    text-align: left;
    padding: 0.5rem 0.75rem;
    border: none;
    border-radius: 0.375rem;
    background: transparent;
    color: var(--text-primary);
    font-size: 0.875rem;
    cursor: pointer;
    transition: background 0.15s;
  }

  .conversation-item:hover {
    background: var(--hover);
  }

  .conversation-item.active {
    background: var(--accent);
    color: white;
  }

  .conversation-title {
    display: block;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .no-conversations {
    color: var(--text-secondary);
    font-size: 0.8rem;
    text-align: center;
    margin-top: 1rem;
  }
</style>
