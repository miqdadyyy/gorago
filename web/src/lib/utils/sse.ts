import type { ConversationMessageItem } from '../types/index.js';

export interface SSECallbacks {
  onStatus: (phase: string) => void;
  onToken: (content: string) => void;
  onDone: (message: ConversationMessageItem) => void;
  onError: (error: string) => void;
  onTitleUpdate?: (title: string) => void;
}

export async function parseSSEStream(
  reader: ReadableStreamDefaultReader<Uint8Array>,
  callbacks: SSECallbacks,
): Promise<void> {
  const decoder = new TextDecoder();
  let buffer = '';
  let receivedDone = false;

  try {
    while (true) {
      const { done, value } = await reader.read();
      if (done) break;

      buffer += decoder.decode(value, { stream: true });

      // Split on double newline to get complete events
      const parts = buffer.split('\n\n');
      // Last part may be incomplete — keep it in the buffer
      buffer = parts.pop() ?? '';

      for (const part of parts) {
        if (!part.trim()) continue;

        let eventType = '';
        let eventData = '';

        for (const line of part.split('\n')) {
          if (line.startsWith('event: ')) {
            eventType = line.slice(7).trim();
          } else if (line.startsWith('data: ')) {
            eventData = line.slice(6);
          }
        }

        if (!eventType || !eventData) continue;

        try {
          const parsed = JSON.parse(eventData);

          switch (eventType) {
            case 'status':
              callbacks.onStatus(parsed.phase);
              break;
            case 'token':
              callbacks.onToken(parsed.content);
              break;
            case 'done':
              receivedDone = true;
              callbacks.onDone(parsed.message);
              break;
            case 'error':
              callbacks.onError(parsed.message);
              break;
            case 'title_update':
              callbacks.onTitleUpdate?.(parsed.title);
              break;
          }
        } catch {
          callbacks.onError(`Failed to parse SSE data: ${eventData}`);
        }
      }
    }
  } finally {
    reader.releaseLock();
  }

  if (!receivedDone) {
    callbacks.onError('Stream ended unexpectedly');
  }
}
