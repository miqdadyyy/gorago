import type { Space } from '../types/index.js';
import { mapSpaceListItem, mapSpaceDetail } from '../types/index.js';
import * as api from '../api/space.js';

let spaceList = $state<Space[]>([]);
let loading = $state(false);
let error = $state<string | null>(null);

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
    } catch (e: any) {
      error = e.message;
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
