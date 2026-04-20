export interface Space {
  id: string;
  name: string;
  description: string;
  documents: Document[];
  createdAt: Date;
}

export type IngestionStatus = 'pending' | 'in_progress' | 'success' | 'failed';

export interface Document {
  id: string;
  name: string;
  url: string;
  pageCount: number;
  ingestionStatus: IngestionStatus;
}

export interface Conversation {
  id: string;
  spaceId: string;
  title: string;
  messages: Message[];
  createdAt: Date;
}

export interface Message {
  id: string;
  role: 'user' | 'assistant';
  content: string;
  sources?: Source[];
  createdAt: Date;
}

export interface Source {
  documentId: string;
  documentName: string;
  page: number;
  verbatimText: string;
}
