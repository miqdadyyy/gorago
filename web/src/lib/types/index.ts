// Backend API response wrapper
export interface ApiResponse<T> {
    metadata: {
        request_uuid: string;
        latency: string;
    };
    data: T;
    message: string;
}

// Ingestion status codes from backend
export const INGESTION_STATUS = {
    UPLOADED: 100,
    EXTRACTING_PAGE: 200,
    FINISH_EXTRACTING_PAGE: 300,
    PROCESS_PAGE_INGESTION: 400,
    PROCESS_PAGE_EMBEDDING: 450,
    FINISH_PAGE_INGESTION: 500,
} as const;

export type IngestionStatusCode = (typeof INGESTION_STATUS)[keyof typeof INGESTION_STATUS];

export type IngestionStatus = 'uploaded' | 'processing' | 'completed' | 'failed';

export function ingestionStatusFromCode(code: number): IngestionStatus {
    if (code >= INGESTION_STATUS.FINISH_PAGE_INGESTION) return 'completed';
    if (code >= INGESTION_STATUS.EXTRACTING_PAGE) return 'processing';
    if (code === INGESTION_STATUS.UPLOADED) return 'uploaded';
    return 'failed';
}

export function ingestionStatusLabel(code: number): string {
    switch (code) {
        case INGESTION_STATUS.UPLOADED:
            return 'Uploaded';
        case INGESTION_STATUS.EXTRACTING_PAGE:
            return 'Extracting pages';
        case INGESTION_STATUS.FINISH_EXTRACTING_PAGE:
            return 'Pages extracted';
        case INGESTION_STATUS.PROCESS_PAGE_INGESTION:
            return 'Processing ingestion';
        case INGESTION_STATUS.PROCESS_PAGE_EMBEDDING:
            return 'Generating embeddings';
        case INGESTION_STATUS.FINISH_PAGE_INGESTION:
            return 'Completed';
        default:
            return 'Unknown';
    }
}

// Backend response types (snake_case matching JSON)
export interface SpaceListItem {
    id: number;
    name: string;
    description: string;
    total_document: number;
    created_at: string | null;
    updated_at: string | null;
}

export interface SpaceDetailDocument {
    id: number;
    name: string;
    file_size: number;
    total_pages: number;
    ingestion_status: number;
    created_at: string | null;
    updated_at: string | null;
}

export interface SpaceDetail {
    id: number;
    name: string;
    description: string;
    total_document: number;
    documents: SpaceDetailDocument[];
    created_at: string | null;
    updated_at: string | null;
}

// Frontend-friendly types
export interface Space {
    id: number;
    name: string;
    description: string;
    totalDocuments: number;
    documents: Document[];
    createdAt: Date | null;
    updatedAt: Date | null;
}

export interface Document {
    id: number;
    name: string;
    fileSize: number;
    totalPages: number;
    ingestionStatus: number;
    createdAt: Date | null;
    updatedAt: Date | null;
}

// Mappers
export function mapSpaceListItem(item: SpaceListItem): Space {
    return {
        id: item.id,
        name: item.name,
        description: item.description,
        totalDocuments: item.total_document,
        documents: [],
        createdAt: item.created_at ? new Date(item.created_at) : null,
        updatedAt: item.updated_at ? new Date(item.updated_at) : null,
    };
}

export function mapSpaceDetail(detail: SpaceDetail): Space {
    return {
        id: detail.id,
        name: detail.name,
        description: detail.description,
        totalDocuments: detail.total_document,
        documents: (detail.documents || []).map(mapDocument),
        createdAt: detail.created_at ? new Date(detail.created_at) : null,
        updatedAt: detail.updated_at ? new Date(detail.updated_at) : null,
    };
}

export function mapDocument(doc: SpaceDetailDocument): Document {
    return {
        id: doc.id,
        name: doc.name,
        fileSize: doc.file_size,
        totalPages: doc.total_pages,
        ingestionStatus: doc.ingestion_status,
        createdAt: doc.created_at ? new Date(doc.created_at) : null,
        updatedAt: doc.updated_at ? new Date(doc.updated_at) : null,
    };
}

// Backend conversation list response types
export interface ConversationListItem {
    id: number;
    title: string;
    created_at: string | null;
    updated_at: string | null;
}

export interface GetConversationListResponse {
    conversations: ConversationListItem[];
}

// Backend conversation response types
export interface ConversationMessageMetadataReference {
    page_number: number;
    verbatim_text: string;
    document_url: string;
}

export interface ConversationMessageMetadata {
    references?: ConversationMessageMetadataReference[];
}

export interface ConversationMessageItem {
    role: string;
    content: string;
    metadata: ConversationMessageMetadata | null;
    created_at: string | null;
    updated_at: string | null;
}

export interface CreateConversationResponse {
    conversation_id: number;
}

export interface GetConversationDetailResponse {
    title: string;
    messages: ConversationMessageItem[];
    created_at: string | null;
    updated_at: string | null;
}

export interface SendMessageResponse {
    message: ConversationMessageItem;
}

// Frontend-friendly chat types
export interface Conversation {
    id: number;
    spaceId: number;
    title: string;
    messages: Message[];
    createdAt: Date;
}

export interface Message {
    role: 'user' | 'assistant';
    content: string;
    sources?: Source[];
    createdAt: Date;
    streaming?: boolean;
    streamingPhase?: 'searching' | 'generating';
}

export interface Source {
    pageNumber: number;
    verbatimText: string;
    documentUrl: string;
}

// Mappers
export function mapConversationMessage(item: ConversationMessageItem): Message {
    const sources: Source[] = (item.metadata?.references ?? []).map(ref => ({
        pageNumber: ref.page_number,
        verbatimText: ref.verbatim_text,
        documentUrl: ref.document_url,
    }));

    return {
        role: item.role === 'user' ? 'user' : 'assistant',
        content: item.content,
        sources: sources.length > 0 ? sources : undefined,
        createdAt: item.created_at ? new Date(item.created_at) : new Date(),
    };
}
