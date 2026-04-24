# RAG Chat Interface — UI Design Spec

## Overview

A Svelte 5 SPA chat interface for interacting with a RAG AI agent. Users organize PDFs into "spaces", then chat within a space. AI responses include source references (document name + page). Clicking a source opens a flyout panel with the PDF page and highlighted verbatim text.

**Scope**: UI and basic frontend logic only. No API integration — all data is mocked/stubbed with the structure ready for future API calls.

## Tech Stack

- **Svelte 5** + TypeScript + Vite (already scaffolded in `web/`)
- **pdfjs-dist** — Mozilla PDF.js for rendering PDF pages to canvas with text layer overlay
- **Client-side routing** — simple DIY hash router (`window.location.hash`), since there are only two routes. No routing library needed.
- **No component library** — clean CSS within Svelte components

## Views & Routes

### 1. Space Manager (`#/`)

Landing page. Grid of space cards.

Each card shows:
- Space name
- Description
- Document count
- "View PDFs" action — expands to show list of PDFs in the space
- Delete action — with confirmation dialog

Actions:
- "Create Space" button opens a modal (name + description inputs)
- Clicking a card navigates to `#/space/:id`

### 2. Chat View (`#/space/:id`)

Two-panel layout (three when flyout is open).

#### Conversation Sidebar (left, ~250px)
- Back button to return to space manager
- "New Chat" button
- List of past conversations for this space, sorted by most recent
- Active conversation highlighted

#### Chat Area (right, flex)
- Messages scroll top to bottom
- User messages aligned right, AI messages aligned left
- AI messages can have **source tags** at the bottom — small colored pills: `📄 Finance101.pdf p.42`
- Text input + send button at the bottom
- Enter or click Send adds the user message; after a simulated delay, a mock AI response appears with random source references

#### PDF Flyout (right, ~400px, push layout)
- Opens when any source tag is clicked — pushes the chat area narrower
- Header: document name, page number, close button
- Body: PDF page rendered on canvas, verbatim text shown in a highlighted quote box below the canvas (text layer highlighting is complex and deferred to the API integration phase)
- Prev/Next page buttons for basic navigation
- Clicking a different source tag switches to that source
- Close via button or Escape key — chat area expands back

## Component Structure

```
web/src/
├── App.svelte                          # Router shell + theme provider
├── lib/
│   ├── stores/
│   │   ├── spaces.ts                   # Space list + active space state
│   │   ├── conversations.ts            # Conversations + messages per space
│   │   ├── ui.ts                       # UI state (flyout open, selected source)
│   │   └── theme.ts                    # Dark/light theme toggle
│   ├── types/
│   │   └── index.ts                    # TypeScript types
│   ├── mock/
│   │   └── data.ts                     # Mock spaces, conversations, messages
│   ├── components/
│   │   ├── SpaceManager/
│   │   │   ├── SpaceManager.svelte     # Grid of space cards
│   │   │   ├── SpaceCard.svelte        # Individual card
│   │   │   └── CreateSpaceModal.svelte # Create space modal
│   │   ├── Chat/
│   │   │   ├── ChatView.svelte         # Main chat layout
│   │   │   ├── ConversationSidebar.svelte
│   │   │   ├── MessageList.svelte      # Scrollable message area
│   │   │   ├── MessageBubble.svelte    # Single message + source tags
│   │   │   ├── SourceTag.svelte        # Clickable source pill
│   │   │   └── ChatInput.svelte        # Input + send button
│   │   ├── PdfFlyout/
│   │   │   ├── PdfFlyout.svelte        # Side panel container
│   │   │   └── PdfViewer.svelte        # PDF page renderer + highlight
│   │   └── ThemeToggle.svelte          # Dark/light mode switch
│   └── utils/
│       └── pdf.ts                      # PDF rendering helpers
```

## Types

```typescript
interface Space {
  id: string;
  name: string;
  description: string;
  documents: Document[];
  createdAt: Date;
}

interface Document {
  id: string;
  name: string;       // e.g. "Finance101.pdf"
  url: string;        // e.g. "/sample.pdf" — path to the PDF file for loading
  pageCount: number;
}

interface Conversation {
  id: string;
  spaceId: string;
  title: string;      // Auto-generated from first user message, truncated to 50 chars
  messages: Message[];
  createdAt: Date;
}

interface Message {
  id: string;
  role: 'user' | 'assistant';
  content: string;
  sources?: Source[];  // Only on assistant messages
  createdAt: Date;
}

interface Source {
  documentId: string;    // References Document.id
  documentName: string;  // Display name, e.g. "Finance101.pdf"
  page: number;
  verbatimText: string;  // The exact text the AI referenced
}
```

## Styling

- **Dark theme** as default, with a toggle to switch to light theme
- Theme state persisted in localStorage
- Clean, modern look — subtle background differences to separate panels, no heavy borders
- Source tags: accent-colored pills with document icon
- Chat bubbles: user in muted color, assistant in slightly different background
- PDF flyout: smooth slide-in CSS transition
- Space cards: hover effects, subtle shadows
- Responsive: desktop-first (1024px+), sidebar collapses on smaller screens

## Mock Behavior

- Creating a space adds it to the in-memory store
- Starting a new chat creates a conversation in the store with title "New Chat", updated to the first user message (truncated to 50 chars) after sending
- Sending a message appends it, then after ~1s delay, a mock AI response is generated with 1-3 random source references pointing to documents in the current space
- PDF flyout loads a sample PDF file (`web/public/sample.pdf`) using pdfjs-dist — place a multi-page (5+ pages) sample PDF there. All mock documents map to this same sample file.
- All state is in-memory — refreshing the page resets to mock data

## Out of Scope

- Authentication / user management
- Real API calls to the Go backend
- PDF upload / ingestion pipeline
- Real LLM / RAG responses
- Mobile-optimized layout
- Conversation delete/rename actions
- PDF text layer highlighting (deferred — using quote box approach for mock phase)
