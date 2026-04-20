import type { Space, Document } from '../types/index.js';
import { mockSpaces } from '../mock/data.js';

let spaceList = $state<Space[]>([...mockSpaces]);

export const spaces = {
  get list() {
    return spaceList;
  },
  addSpace(name: string, description: string) {
    const newSpace: Space = {
      id: crypto.randomUUID(),
      name,
      description,
      documents: [],
      createdAt: new Date(),
    };
    spaceList.push(newSpace);
    return newSpace;
  },
  deleteSpace(id: string) {
    spaceList = spaceList.filter((s) => s.id !== id);
  },
  getSpace(id: string) {
    return spaceList.find((s) => s.id === id);
  },
  uploadDocument(spaceId: string, file: File) {
    const space = spaceList.find((s) => s.id === spaceId);
    if (!space) return;

    const doc: Document = {
      id: crypto.randomUUID(),
      name: file.name,
      url: URL.createObjectURL(file),
      pageCount: 0,
      ingestionStatus: 'pending',
    };
    space.documents.push(doc);

    // Simulate ingestion: pending → in_progress → success/failed
    setTimeout(() => {
      doc.ingestionStatus = 'in_progress';
    }, 500);

    setTimeout(() => {
      // 80% chance success, 20% chance failure
      doc.ingestionStatus = Math.random() > 0.2 ? 'success' : 'failed';
      if (doc.ingestionStatus === 'success') {
        doc.pageCount = Math.floor(Math.random() * 20) + 5;
      }
    }, 2000 + Math.random() * 2000);
  },
  retryIngestion(spaceId: string, documentId: string) {
    const space = spaceList.find((s) => s.id === spaceId);
    if (!space) return;
    const doc = space.documents.find((d) => d.id === documentId);
    if (!doc) return;

    doc.ingestionStatus = 'pending';
    setTimeout(() => {
      doc.ingestionStatus = 'in_progress';
    }, 500);
    setTimeout(() => {
      doc.ingestionStatus = 'success';
      doc.pageCount = Math.floor(Math.random() * 20) + 5;
    }, 2000 + Math.random() * 2000);
  },
  removeDocument(spaceId: string, documentId: string) {
    const space = spaceList.find((s) => s.id === spaceId);
    if (!space) return;
    space.documents = space.documents.filter((d) => d.id !== documentId);
  },
};
