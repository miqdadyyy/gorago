import type { Space } from '../types/index.js';
import { mapSpaceListItem, mapSpaceDetail } from '../types/index.js';
import * as api from '../api/space.js';
import { subscribeDocumentStatus } from '../api/space.js';

let spaceList = $state<Space[]>([]);
let loading = $state(false);
let error = $state<string | null>(null);
// Track active document status SSE subscriptions per space
const activeSubscriptions = new Map<number, AbortController>();

export const spaces = {
  get list() {
    return spaceList;
  },
  get loading() {
    return loading;
  },
  get error() {
    return error;
  },
  async fetchSpaces() {
    loading = true;
    error = null;
    try {
      const response = await api.listSpaces();
      spaceList = (response.data?.spaces || []).map(mapSpaceListItem);
    } catch (e: any) {
      error = e.message;
    } finally {
      loading = false;
    }
  },
  async addSpace(name: string, description: string) {
    loading = true;
    error = null;
    try {
      await api.createSpace({ name, description });
      // Re-fetch to get the created space with server-assigned ID
      await this.fetchSpaces();
    } catch (e: any) {
      error = e.message;
    } finally {
      loading = false;
    }
  },
  async fetchSpace(id: number) {
    loading = true;
    error = null;
    try {
      const response = await api.getSpaceDetail(id);
      if (response.data) {
        const space = mapSpaceDetail(response.data);
        const index = spaceList.findIndex(s => s.id === id);
        if (index !== -1) {
          spaceList[index] = space;
        } else {
          spaceList.push(space);
        }
      }
    } catch (e: any) {
      error = e.message;
    } finally {
      loading = false;
    }
  },
  async deleteSpace(id: number) {
    try {
      await api.deleteSpace(id);
      spaceList = spaceList.filter((s) => s.id !== id);
    } catch (e: any) {
      error = e.message;
    }
  },
  getSpace(id: number) {
    return spaceList.find((s) => s.id === id);
  },
  async uploadDocuments(spaceId: number, files: File[]) {
    const space = spaceList.find((s) => s.id === spaceId);
    if (!space) return;

    try {
      await api.uploadDocuments(spaceId, files);
      // Re-fetch space detail to get updated document list
      await this.fetchSpace(spaceId);
      // Subscribe to document status updates via SSE
      this.subscribeDocumentStatus(spaceId);
    } catch (e: any) {
      error = e.message;
    }
  },
  subscribeDocumentStatus(spaceId: number) {
    // Abort any existing subscription for this space
    const existing = activeSubscriptions.get(spaceId);
    if (existing) existing.abort();

    const controller = subscribeDocumentStatus(spaceId, {
      onStatus(event) {
        const space = spaceList.find((s) => s.id === spaceId);
        if (!space) return;
        const doc = space.documents.find((d) => d.id === event.document_id);
        if (doc) {
          doc.ingestionStatus = event.ingestion_status;
          doc.totalPages = event.total_pages;
        }
      },
      onDone() {
        activeSubscriptions.delete(spaceId);
      },
      onError(errorMsg) {
        console.error('Document status stream error:', errorMsg);
        activeSubscriptions.delete(spaceId);
      },
    });

    activeSubscriptions.set(spaceId, controller);
  },
  unsubscribeDocumentStatus(spaceId: number) {
    const controller = activeSubscriptions.get(spaceId);
    if (controller) {
      controller.abort();
      activeSubscriptions.delete(spaceId);
    }
  },
  async removeDocument(spaceId: number, documentId: number) {
    const space = spaceList.find((s) => s.id === spaceId);
    if (!space) return;
    try {
      await api.deleteSpaceDocument(spaceId, documentId);
      space.documents = space.documents.filter((d) => d.id !== documentId);
      space.totalDocuments = Math.max(0, space.totalDocuments - 1);
    } catch (e: any) {
      error = e.message;
    }
  },
};
