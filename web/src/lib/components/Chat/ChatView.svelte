<script lang="ts">
  import { spaces } from '../../stores/spaces.svelte.js';
  import { conversations } from '../../stores/conversations.svelte.js';
  import { ui, setActiveConversation } from '../../stores/ui.svelte.js';
  import ConversationSidebar from './ConversationSidebar.svelte';
  import MessageList from './MessageList.svelte';
  import ChatInput from './ChatInput.svelte';
  import PdfFlyout from '../PdfFlyout/PdfFlyout.svelte';
  import { onMount } from 'svelte';

  let { spaceId }: { spaceId: number } = $props();

  let isTyping = $state(false);

  onMount(async () => {
    if (!spaces.getSpace(spaceId)) {
      spaces.fetchSpace(spaceId);
    }
    // Fetch conversation list for this space
    await conversations.fetchConversations(spaceId);

    // Auto-select first conversation if none active for this space
    const spaceConvs = conversations.getConversationsForSpace(spaceId);
    if (spaceConvs.length > 0) {
      setActiveConversation(spaceConvs[0].id);
      await conversations.fetchConversationDetail(spaceConvs[0].id);
    }
  });

  let activeConversation = $derived(
    ui.activeConversationId ? conversations.getConversation(ui.activeConversationId) : undefined,
  );

  let messages = $derived(activeConversation?.messages ?? []);

  async function handleSend(text: string) {
    if (!ui.activeConversationId) return;

    isTyping = true;
    try {
      await conversations.sendMessage(ui.activeConversationId, text);
    } finally {
      isTyping = false;
    }
  }
</script>

<div class="chat-view">
  <ConversationSidebar {spaceId} />
  <div class="chat-area" class:flyout-open={ui.flyoutOpen}>
    <MessageList {messages} />
    <ChatInput onsend={handleSend} disabled={isTyping} />
  </div>
  {#if ui.flyoutOpen}
    <PdfFlyout />
  {/if}
</div>

<style>
  .chat-view {
    display: flex;
    height: 100%;
  }

  .chat-area {
    flex: 1;
    display: flex;
    flex-direction: column;
    min-width: 0;
    transition: flex 0.3s ease;
  }

  .chat-area.flyout-open {
    flex: 1 1 0%;
  }
</style>
