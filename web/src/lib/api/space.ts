import type { ApiResponse, SpaceListItem, SpaceDetail } from '../types/index.js';

export interface CreateSpaceRequest {
  name: string;
  description: string;
}

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080/api/space';

export async function listSpaces(): Promise<ApiResponse<{ spaces: SpaceListItem[] }>> {
  const response = await fetch(API_BASE_URL);
  if (!response.ok) {
    throw new Error('Failed to fetch spaces');
  }
  return response.json();
}

export async function createSpace(data: CreateSpaceRequest): Promise<ApiResponse<null>> {
  const response = await fetch(API_BASE_URL, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(data),
  });
  if (!response.ok) {
    throw new Error('Failed to create space');
  }
  return response.json();
}

export async function getSpaceDetail(id: number): Promise<ApiResponse<SpaceDetail>> {
  const response = await fetch(`${API_BASE_URL}/${id}`);
  if (!response.ok) {
    throw new Error('Failed to fetch space detail');
  }
  return response.json();
}

export async function uploadDocuments(spaceId: number, files: File[]): Promise<ApiResponse<null>> {
  const formData = new FormData();
  for (const file of files) {
    formData.append('files', file);
  }

  const response = await fetch(`${API_BASE_URL}/${spaceId}/documents`, {
    method: 'POST',
    body: formData,
  });
  if (!response.ok) {
    throw new Error('Failed to upload documents');
  }
  return response.json();
}

export async function deleteSpace(id: number): Promise<ApiResponse<null>> {
  const response = await fetch(`${API_BASE_URL}/${id}`, {
    method: 'DELETE',
  });
  if (!response.ok) {
    throw new Error('Failed to delete space');
  }
  return response.json();
}

export interface DocumentStatusEvent {
  document_id: number;
  ingestion_status: number;
  total_pages: number;
  file_name: string;
}

export interface DocumentStatusSSECallbacks {
  onStatus: (event: DocumentStatusEvent) => void;
  onDone: () => void;
  onError: (error: string) => void;
}

export function subscribeDocumentStatus(
  spaceId: number,
  callbacks: DocumentStatusSSECallbacks,
): AbortController {
  const controller = new AbortController();

  fetch(`${API_BASE_URL}/${spaceId}/documents/status`, {
    signal: controller.signal,
  })
    .then(async (response) => {
      if (!response.ok) {
        callbacks.onError('Failed to connect to document status stream');
        return;
      }
      if (!response.body) {
        callbacks.onError('No response body for streaming');
        return;
      }

      const reader = response.body.getReader();
      const decoder = new TextDecoder();
      let buffer = '';

      try {
        while (true) {
          const { done, value } = await reader.read();
          if (done) break;

          buffer += decoder.decode(value, { stream: true });
          const parts = buffer.split('\n\n');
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
              if (eventType === 'status') {
                callbacks.onStatus(parsed);
              } else if (eventType === 'done') {
                callbacks.onDone();
              }
            } catch {
              callbacks.onError(`Failed to parse SSE data: ${eventData}`);
            }
          }
        }
      } finally {
        reader.releaseLock();
      }
    })
    .catch((err) => {
      if (err.name !== 'AbortError') {
        callbacks.onError(err.message);
      }
    });

  return controller;
}

export async function deleteSpaceDocument(spaceId: number, documentId: number): Promise<ApiResponse<null>> {
  const response = await fetch(`${API_BASE_URL}/${spaceId}/documents/${documentId}`, {
    method: 'DELETE',
  });
  if (!response.ok) {
    throw new Error('Failed to delete document');
  }
  return response.json();
}
