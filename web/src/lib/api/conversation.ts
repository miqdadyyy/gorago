import type { ApiResponse, GetConversationListResponse, CreateConversationResponse, GetConversationDetailResponse } from '../types/index.js';
import type { SSECallbacks } from '../utils/sse.js';
import { parseSSEStream } from '../utils/sse.js';

const SPACE_API_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080/api/space';
const CONVERSATION_API_URL = import.meta.env.VITE_CONVERSATION_API_BASE_URL || 'http://localhost:8080/api/conversation';

export async function getConversationList(spaceId: number): Promise<ApiResponse<GetConversationListResponse>> {
  const response = await fetch(`${SPACE_API_URL}/${spaceId}/conversation`);
  if (!response.ok) {
    throw new Error('Failed to fetch conversation list');
  }
  return response.json();
}

export async function createConversation(spaceId: number): Promise<ApiResponse<CreateConversationResponse>> {
  const response = await fetch(`${SPACE_API_URL}/${spaceId}/conversation`, {
    method: 'POST',
  });
  if (!response.ok) {
    throw new Error('Failed to create conversation');
  }
  return response.json();
}

export async function getConversationDetail(conversationId: number): Promise<ApiResponse<GetConversationDetailResponse>> {
  const response = await fetch(`${CONVERSATION_API_URL}/${conversationId}`);
  if (!response.ok) {
    throw new Error('Failed to fetch conversation detail');
  }
  return response.json();
}

export async function sendMessageStream(
  conversationId: number,
  content: string,
  callbacks: SSECallbacks,
): Promise<void> {
  const response = await fetch(`${CONVERSATION_API_URL}/${conversationId}/message`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({ content }),
  });
  if (!response.ok) {
    throw new Error('Failed to send message');
  }
  if (!response.body) {
    throw new Error('No response body for streaming');
  }

  await parseSSEStream(response.body.getReader(), callbacks);
}
