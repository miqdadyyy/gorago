import type { Conversation, Message } from '../types/index.js';
import { mapConversationMessage } from '../types/index.js';
import * as api from '../api/conversation.js';

let conversationList = $state<Conversation[]>([]);
let loading = $state(false);
let error = $state<string | null>(null);

export const conversations = {
  get list() {
    return conversationList;
  },
  get loading() {
    return loading;
  },
  get error() {
    return error;
  },
  getConversationsForSpace(spaceId: number) {
    return conversationList
      .filter((c) => c.spaceId === spaceId)
      .sort((a, b) => b.createdAt.getTime() - a.createdAt.getTime());
  },
  async fetchConversations(spaceId: number) {
    loading = true;
    error = null;
    try {
      const response = await api.getConversationList(spaceId);
      const items = response.data?.conversations ?? [];
      // Replace conversations for this space (keep other spaces intact)
      conversationList = [
        ...conversationList.filter((c) => c.spaceId !== spaceId),
        ...items.map((item) => ({
          id: item.id,
          spaceId,
          title: item.title,
          messages: [] as Message[],
          createdAt: item.created_at ? new Date(item.created_at) : new Date(),
        })),
      ];
    } catch (e: any) {
      error = e.message;
    } finally {
      loading = false;
    }
  },
  async createConversation(spaceId: number): Promise<Conversation | null> {
    try {
      const response = await api.createConversation(spaceId);
      const newConversation: Conversation = {
        id: response.data.conversation_id,
        spaceId,
        title: 'New Chat',
        messages: [],
        createdAt: new Date(),
      };
      conversationList.push(newConversation);
      return newConversation;
    } catch (e: any) {
      error = e.message;
      return null;
    }
  },
  async fetchConversationDetail(conversationId: number) {
    loading = true;
    error = null;
    try {
      const response = await api.getConversationDetail(conversationId);
      const detail = response.data;
      const conv = conversationList.find((c) => c.id === conversationId);
      if (conv) {
        conv.title = detail.title;
        conv.messages = (detail.messages ?? []).map(mapConversationMessage);
      }
    } catch (e: any) {
      error = e.message;
    } finally {
      loading = false;
    }
  },
  async sendMessage(conversationId: number, content: string): Promise<Message | null> {
    const conversation = conversationList.find((c) => c.id === conversationId);
    if (!conversation) return null;

    // Add user message locally
    const userMessage: Message = {
      role: 'user',
      content,
      createdAt: new Date(),
    };
    conversation.messages.push(userMessage);

    // Update title on first user message
    if (conversation.messages.filter((m) => m.role === 'user').length === 1) {
      conversation.title = content.length > 50 ? content.slice(0, 50) + '...' : content;
    }

    try {
      const response = await api.sendMessage(conversationId, content);
      const assistantMessage = mapConversationMessage(response.data.message);
      conversation.messages.push(assistantMessage);
      return assistantMessage;
    } catch (e: any) {
      error = e.message;
      return null;
    }
  },
  getConversation(id: number) {
    return conversationList.find((c) => c.id === id);
  },
};
