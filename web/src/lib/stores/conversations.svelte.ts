import type { Conversation, Message } from '../types/index.js';
import { mapConversationMessage } from '../types/index.js';
import { getConversationList, createConversation, getConversationDetail, sendMessageStream } from '../api/conversation.js';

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
      const response = await getConversationList(spaceId);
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
      const response = await createConversation(spaceId);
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
      const response = await getConversationDetail(conversationId);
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

    const isFirstMessage = conversation.messages.filter((m) => m.role === 'user').length === 0;

    // Add user message locally
    const userMessage: Message = {
      role: 'user',
      content,
      createdAt: new Date(),
    };
    conversation.messages.push(userMessage);

    // Add placeholder assistant message — push first, then get the
    // proxied reference from the array so Svelte 5 reactivity works.
    conversation.messages.push({
      role: 'assistant',
      content: '',
      createdAt: new Date(),
      streaming: true,
      streamingPhase: 'searching',
    });
    const placeholder = conversation.messages[conversation.messages.length - 1];

    let titleReceived = false;

    try {
      await sendMessageStream(conversationId, content, {
        onStatus(phase) {
          placeholder.streamingPhase = phase as 'searching' | 'generating';
        },
        onToken(tokenContent) {
          placeholder.content += tokenContent;
        },
        onDone(message) {
          // Replace placeholder with authoritative message
          const mapped = mapConversationMessage(message);
          placeholder.content = mapped.content;
          placeholder.sources = mapped.sources;
          placeholder.createdAt = mapped.createdAt;
          placeholder.streaming = false;
          placeholder.streamingPhase = undefined;
        },
        onTitleUpdate(title) {
          titleReceived = true;
          conversation.title = title;
        },
        onError(errorMsg) {
          placeholder.content = placeholder.content || `Error: ${errorMsg}`;
          placeholder.streaming = false;
          placeholder.streamingPhase = undefined;
          error = errorMsg;
        },
      });

      // Fallback: if first message and title wasn't received via SSE,
      // re-fetch from server to get the LLM-generated title
      if (isFirstMessage && !titleReceived) {
        try {
          const response = await getConversationDetail(conversationId);
          if (response.data?.title && response.data.title !== 'New Chat') {
            conversation.title = response.data.title;
          }
        } catch {
          // Ignore — title update is best-effort
        }
      }

      return placeholder;
    } catch (e: any) {
      placeholder.content = placeholder.content || `Error: ${e.message}`;
      placeholder.streaming = false;
      placeholder.streamingPhase = undefined;
      error = e.message;
      return null;
    }
  },
  getConversation(id: number) {
    return conversationList.find((c) => c.id === id);
  },
};
