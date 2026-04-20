import type { Conversation, Source } from '../types/index.js';
import { mockConversations } from '../mock/data.js';

let conversationList = $state<Conversation[]>([...mockConversations]);

export const conversations = {
  get list() {
    return conversationList;
  },
  getConversationsForSpace(spaceId: string) {
    return conversationList
      .filter((c) => c.spaceId === spaceId)
      .sort((a, b) => b.createdAt.getTime() - a.createdAt.getTime());
  },
  addConversation(spaceId: string) {
    const newConversation: Conversation = {
      id: crypto.randomUUID(),
      spaceId,
      title: 'New Chat',
      messages: [],
      createdAt: new Date(),
    };
    conversationList.push(newConversation);
    return newConversation;
  },
  addMessage(conversationId: string, role: 'user' | 'assistant', content: string, sources?: Source[]) {
    const conversation = conversationList.find((c) => c.id === conversationId);
    if (!conversation) return;

    conversation.messages.push({
      id: crypto.randomUUID(),
      role,
      content,
      sources,
      createdAt: new Date(),
    });

    // Update title on first user message
    if (role === 'user' && conversation.messages.filter((m) => m.role === 'user').length === 1) {
      conversation.title = content.length > 50 ? content.slice(0, 50) + '...' : content;
    }
  },
  getConversation(id: string) {
    return conversationList.find((c) => c.id === id);
  },
};
