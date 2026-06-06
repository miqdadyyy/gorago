import type { Space, Conversation } from '../types/index.js';
import { INGESTION_STATUS } from '../types/index.js';

export const mockSpaces: Space[] = [
  {
    id: 1,
    name: 'Finance',
    description: 'Financial reports and analysis documents',
    totalDocuments: 3,
    documents: [
      { id: 1, name: 'Q4 Earnings Report.pdf', fileSize: 1024000, totalPages: 12, ingestionStatus: INGESTION_STATUS.FINISH_PAGE_INGESTION, createdAt: null, updatedAt: null },
      { id: 2, name: 'Annual Budget 2025.pdf', fileSize: 820000, totalPages: 8, ingestionStatus: INGESTION_STATUS.FINISH_PAGE_INGESTION, createdAt: null, updatedAt: null },
      { id: 3, name: 'Investment Strategy.pdf', fileSize: 1500000, totalPages: 15, ingestionStatus: INGESTION_STATUS.EXTRACTING_PAGE, createdAt: null, updatedAt: null },
    ],
    createdAt: new Date('2025-11-01'),
    updatedAt: null,
  },
  {
    id: 2,
    name: 'Mathematics',
    description: 'Mathematics textbooks and reference material',
    totalDocuments: 2,
    documents: [
      { id: 4, name: 'Linear Algebra Fundamentals.pdf', fileSize: 2400000, totalPages: 24, ingestionStatus: INGESTION_STATUS.FINISH_PAGE_INGESTION, createdAt: null, updatedAt: null },
      { id: 5, name: 'Calculus Reference.pdf', fileSize: 1800000, totalPages: 18, ingestionStatus: INGESTION_STATUS.UPLOADED, createdAt: null, updatedAt: null },
    ],
    createdAt: new Date('2025-12-15'),
    updatedAt: null,
  },
];

export const mockConversations: Conversation[] = [
  {
    id: 'conv-1',
    spaceId: '1',
    title: 'Q4 earnings summary',
    messages: [
      {
        id: 'msg-1',
        role: 'user',
        content: 'Can you summarize the Q4 earnings report?',
        createdAt: new Date('2026-01-10T10:00:00'),
      },
      {
        id: 'msg-2',
        role: 'assistant',
        content:
          'Based on the Q4 Earnings Report, revenue increased by 15% year-over-year to $4.2 billion. Operating margins improved to 22%, driven by cost optimization initiatives. The company also reported strong free cash flow of $890 million.',
        sources: [
          {
            documentId: '1',
            documentName: 'Q4 Earnings Report.pdf',
            page: 3,
            verbatimText:
              'Total revenue for Q4 reached $4.2 billion, representing a 15% increase compared to the same quarter last year.',
          },
          {
            documentId: '1',
            documentName: 'Q4 Earnings Report.pdf',
            page: 7,
            verbatimText:
              'Operating margins improved to 22% as a result of ongoing cost optimization programs.',
          },
        ],
        createdAt: new Date('2026-01-10T10:00:05'),
      },
      {
        id: 'msg-3',
        role: 'user',
        content: 'What about the investment outlook?',
        createdAt: new Date('2026-01-10T10:01:00'),
      },
      {
        id: 'msg-4',
        role: 'assistant',
        content:
          'The investment strategy document outlines a cautious but optimistic approach for 2026. Key priorities include expanding into emerging markets and increasing R&D spending by 10%.',
        sources: [
          {
            documentId: '3',
            documentName: 'Investment Strategy.pdf',
            page: 5,
            verbatimText:
              'For 2026, the firm recommends a diversified approach with increased allocation to emerging market equities and a 10% boost in R&D investment.',
          },
        ],
        createdAt: new Date('2026-01-10T10:01:05'),
      },
    ],
    createdAt: new Date('2026-01-10T10:00:00'),
  },
  {
    id: 'conv-2',
    spaceId: '1',
    title: 'Budget allocation questions',
    messages: [
      {
        id: 'msg-5',
        role: 'user',
        content: 'How is the 2025 budget allocated across departments?',
        createdAt: new Date('2026-01-12T14:00:00'),
      },
      {
        id: 'msg-6',
        role: 'assistant',
        content:
          'The 2025 annual budget allocates 35% to Engineering, 25% to Sales & Marketing, 20% to Operations, 12% to R&D, and 8% to General & Administrative expenses.',
        sources: [
          {
            documentId: '2',
            documentName: 'Annual Budget 2025.pdf',
            page: 2,
            verbatimText:
              'Department allocation: Engineering 35%, Sales & Marketing 25%, Operations 20%, R&D 12%, G&A 8%.',
          },
        ],
        createdAt: new Date('2026-01-12T14:00:05'),
      },
      {
        id: 'msg-7',
        role: 'user',
        content: 'Is R&D spending increasing compared to last year?',
        createdAt: new Date('2026-01-12T14:01:00'),
      },
    ],
    createdAt: new Date('2026-01-12T14:00:00'),
  },
  {
    id: 'conv-3',
    spaceId: '2',
    title: 'Eigenvalue decomposition help',
    messages: [
      {
        id: 'msg-8',
        role: 'user',
        content: 'Can you explain eigenvalue decomposition from the linear algebra textbook?',
        createdAt: new Date('2026-02-05T09:00:00'),
      },
      {
        id: 'msg-9',
        role: 'assistant',
        content:
          'Eigenvalue decomposition factors a matrix A into the form A = PDP⁻¹, where P is a matrix of eigenvectors and D is a diagonal matrix of eigenvalues. This is useful for understanding linear transformations and solving systems of differential equations.',
        sources: [
          {
            documentId: '4',
            documentName: 'Linear Algebra Fundamentals.pdf',
            page: 14,
            verbatimText:
              'Theorem 5.2: A square matrix A can be decomposed as A = PDP⁻¹ where D is diagonal with eigenvalues λ₁, λ₂, ..., λₙ and P contains the corresponding eigenvectors.',
          },
        ],
        createdAt: new Date('2026-02-05T09:00:05'),
      },
    ],
    createdAt: new Date('2026-02-05T09:00:00'),
  },
];
