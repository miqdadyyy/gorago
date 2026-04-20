<script lang="ts">
  import type { Source } from '../../types/index.js';
  import { spaces } from '../../stores/spaces.svelte';
  import { conversations } from '../../stores/conversations.svelte';
  import { ui, setActiveConversation } from '../../stores/ui.svelte';
  import ConversationSidebar from './ConversationSidebar.svelte';
  import MessageList from './MessageList.svelte';
  import ChatInput from './ChatInput.svelte';
  import PdfFlyout from '../PdfFlyout/PdfFlyout.svelte';

  let { spaceId }: { spaceId: string } = $props();

  let isTyping = $state(false);

  const cannedResponses = [
    'Based on the documents in this space, here is what I found relevant to your question.',
    'I found several references across the uploaded documents that address your query.',
    'Here is a summary drawn from the available sources in this space.',
    'According to the documents, the following information is most pertinent.',
    'After reviewing the relevant materials, I can provide the following insights.',
  ];

  // Initialize: select or create a conversation for this space
  $effect(() => {
    const spaceConvs = conversations.getConversationsForSpace(spaceId);
    const activeId = ui.activeConversationId;

    // If activeConversationId is set and belongs to this space, keep it
    if (activeId) {
      const active = conversations.getConversation(activeId);
      if (active && active.spaceId === spaceId) return;
    }

    // Otherwise select the most recent, or create a new one
    if (spaceConvs.length > 0) {
      setActiveConversation(spaceConvs[0].id);
    } else {
      const newConv = conversations.addConversation(spaceId);
      setActiveConversation(newConv.id);
    }
  });

  let activeConversation = $derived(
    ui.activeConversationId ? conversations.getConversation(ui.activeConversationId) : undefined,
  );

  let messages = $derived(activeConversation?.messages ?? []);

  function generateMockSources(): Source[] {
    const space = spaces.getSpace(spaceId);
    if (!space || space.documents.length === 0) return [];

    const count = Math.floor(Math.random() * 3) + 1;
    const sources: Source[] = [];
    const shuffled = [...space.documents].sort(() => Math.random() - 0.5);

    for (let i = 0; i < Math.min(count, shuffled.length); i++) {
      const doc = shuffled[i];
      sources.push({
        documentId: doc.id,
        documentName: doc.name,
        page: Math.floor(Math.random() * doc.pageCount) + 1,
        verbatimText: 'Relevant excerpt from the document pertaining to the query.',
      });
    }

    return sources;
  }

  function handleSend(text: string) {
    if (!ui.activeConversationId) return;

    conversations.addMessage(ui.activeConversationId, 'user', text);
    isTyping = true;

    const delay = 800 + Math.random() * 400;
    const convId = ui.activeConversationId;

    setTimeout(() => {
      const responseText = cannedResponses[Math.floor(Math.random() * cannedResponses.length)];
      const sources = generateMockSources();
      conversations.addMessage(convId, 'assistant', responseText, sources);
      isTyping = false;
    }, delay);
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
