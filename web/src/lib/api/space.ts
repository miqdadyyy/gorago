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

export async function deleteSpaceDocument(spaceId: number, documentId: number): Promise<ApiResponse<null>> {
  const response = await fetch(`${API_BASE_URL}/${spaceId}/documents/${documentId}`, {
    method: 'DELETE',
  });
  if (!response.ok) {
    throw new Error('Failed to delete document');
  }
  return response.json();
}
