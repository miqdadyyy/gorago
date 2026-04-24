# RAG Chat UI Implementation Plan

> **For agentic workers:** REQUIRED: Use superpowers:subagent-driven-development (if subagents available) or superpowers:executing-plans to implement this plan. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a Svelte 5 SPA chat interface for RAG with spaces, conversations, inline source references, and a PDF flyout viewer — all with mock data.

**Architecture:** Hash-based SPA with two views (Space Manager, Chat View). Svelte 5 runes for state management. All data mocked in-memory. pdfjs-dist for PDF rendering in the flyout panel.

**Tech Stack:** Svelte 5, TypeScript, Vite, pdfjs-dist

**Spec:** `docs/superpowers/specs/2026-04-20-rag-chat-ui-design.md`

---

## File Structure

```
web/src/
├── App.svelte                              # Hash router + theme provider
├── app.css                                 # Global CSS variables (dark/light themes)
├── main.ts                                 # Mount point (existing)
├── lib/
│   ├── types/
│   │   └── index.ts                        # All TypeScript interfaces
│   ├── stores/
│   │   ├── theme.ts                        # Dark/light toggle, persisted to localStorage
│   │   ├── spaces.ts                       # Space CRUD + active space
│   │   ├── conversations.ts                # Conversation + message state per space
│   │   └── ui.ts                           # Flyout state, selected source
│   ├── mock/
│   │   └── data.ts                         # Seed data: spaces, docs, conversations, messages
│   ├── utils/
│   │   └── pdf.ts                          # pdfjs-dist helpers: load doc, render page to canvas
│   └── components/
│       ├── ThemeToggle.svelte              # Sun/moon icon button
│       ├── SpaceManager/
│       │   ├── SpaceManager.svelte         # Grid layout + create button
│       │   ├── SpaceCard.svelte            # Card with name, desc, doc count, actions
│       │   └── CreateSpaceModal.svelte     # Modal form: name + description
│       ├── Chat/
│       │   ├── ChatView.svelte             # Main layout: sidebar + chat + flyout
│       │   ├── ConversationSidebar.svelte  # Left panel: back btn, new chat, conversation list
│       │   ├── MessageList.svelte          # Scrollable message container, auto-scroll
│       │   ├── MessageBubble.svelte        # Single message: content + source tags (if assistant)
│       │   ├── SourceTag.svelte            # Clickable pill: 📄 name p.N
│       │   └── ChatInput.svelte            # Textarea + send button
│       └── PdfFlyout/
│           ├── PdfFlyout.svelte            # Slide-in panel container
│           └── PdfViewer.svelte            # Canvas PDF render + verbatim quote box
```

---

## Chunk 1: Foundation (Types, Stores, Theme, Router)

### Task 1: Install pdfjs-dist dependency

**Files:**
- Modify: `web/package.json`

- [ ] **Step 1: Install pdfjs-dist**

```bash
cd web && bun add pdfjs-dist
```

- [ ] **Step 2: Verify install**

```bash
cd web && bun run check
```

Expected: no type errors

---

### Task 2: Types

**Files:**
- Create: `web/src/lib/types/index.ts`

- [ ] **Step 1: Create types file**

```typescript
export interface Space {
  id: string;
  name: string;
  description: string;
  documents: Document[];
  createdAt: Date;
}

export interface Document {
  id: string;
  name: string;
  url: string;
  pageCount: number;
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
```

- [ ] **Step 2: Verify**

```bash
cd web && bun run check
```

---

### Task 3: Theme store + global CSS

**Files:**
- Create: `web/src/lib/stores/theme.ts`
- Modify: `web/src/app.css` (replace boilerplate with theme variables)

- [ ] **Step 1: Create theme store**

```typescript
import { $state } from 'svelte/reactivity';

const STORAGE_KEY = 'gorago-theme';

function createThemeStore() {
  const stored = localStorage.getItem(STORAGE_KEY);
  let current = $state<'dark' | 'light'>(stored === 'light' ? 'light' : 'dark');

  return {
    get current() { return current; },
    toggle() {
      current = current === 'dark' ? 'light' : 'dark';
      localStorage.setItem(STORAGE_KEY, current);
      document.documentElement.setAttribute('data-theme', current);
    },
    init() {
      document.documentElement.setAttribute('data-theme', current);
    }
  };
}

export const theme = createThemeStore();
```

- [ ] **Step 2: Replace app.css with theme variables**

Replace the entire content of `web/src/app.css` with CSS custom properties for both themes. Define variables for:
- `--bg-primary`, `--bg-secondary`, `--bg-tertiary` — panel backgrounds
- `--text-primary`, `--text-secondary` — text colors
- `--accent` — accent color for source tags, active items
- `--border` — subtle borders
- `--shadow` — card shadows
- `--user-bubble`, `--assistant-bubble` — chat bubble backgrounds
- `--input-bg` — input field background
- `--hover` — hover state background

Dark theme as `:root` / `[data-theme="dark"]`, light theme as `[data-theme="light"]`.

Also include base resets: `box-sizing: border-box`, `margin: 0`, `font-family`, `color`, `background` using the variables.

- [ ] **Step 3: Verify dev server starts**

```bash
cd web && bun run dev
```

Open in browser, confirm dark background renders.

---

### Task 4: Stores (spaces, conversations, ui)

**Files:**
- Create: `web/src/lib/stores/spaces.ts`
- Create: `web/src/lib/stores/conversations.ts`
- Create: `web/src/lib/stores/ui.ts`

- [ ] **Step 1: Create spaces store**

Exports:
- `spaces` — reactive array of `Space[]`, initialized from mock data
- `addSpace(name, description)` — creates a new space with empty documents
- `deleteSpace(id)` — removes a space by id
- `getSpace(id)` — returns a space by id

Use Svelte 5 `$state` runes.

- [ ] **Step 2: Create conversations store**

Exports:
- `conversations` — reactive array of `Conversation[]`, initialized from mock data
- `getConversationsForSpace(spaceId)` — returns conversations filtered by space, sorted by most recent
- `addConversation(spaceId)` — creates a new conversation with title "New Chat"
- `addMessage(conversationId, role, content, sources?)` — appends a message; if it's the first user message, updates conversation title (truncated to 50 chars)
- `getConversation(id)` — returns a conversation by id

- [ ] **Step 3: Create UI store**

Exports:
- `ui` — reactive object with:
  - `flyoutOpen: boolean`
  - `selectedSource: Source | null`
  - `activeConversationId: string | null`
- `openFlyout(source)` — sets selectedSource and flyoutOpen = true
- `closeFlyout()` — resets flyout state
- `setActiveConversation(id)` — sets activeConversationId

- [ ] **Step 4: Verify**

```bash
cd web && bun run check
```

---

### Task 5: Mock data

**Files:**
- Create: `web/src/lib/mock/data.ts`

- [ ] **Step 1: Create mock data**

Create seed data with:
- 2 spaces: "Finance" (3 docs) and "Mathematics" (2 docs)
- Each document has `url: "/sample.pdf"` (all point to same sample file)
- 2 conversations for Finance space with 3-4 messages each, some with source references
- 1 conversation for Mathematics space with 2 messages

Export as `mockSpaces`, `mockConversations`.

- [ ] **Step 2: Place a sample PDF in public/**

```bash
# Download a small public-domain sample PDF (or create a simple one)
# Place at web/public/sample.pdf
```

Any multi-page PDF will work. The implementer should find or create a sample PDF with 5+ pages.

---

### Task 6: Hash router + App.svelte

**Files:**
- Modify: `web/src/App.svelte`

- [ ] **Step 1: Implement hash router in App.svelte**

Replace boilerplate content. App.svelte should:
- On mount, call `theme.init()`
- Listen to `hashchange` event
- Parse hash: `#/` → show SpaceManager, `#/space/:id` → show ChatView with spaceId prop
- Default to `#/` if no hash
- Include a header bar with app name ("Gorago") and ThemeToggle component
- Render the active view below the header

- [ ] **Step 2: Remove boilerplate files**

Delete `web/src/lib/Counter.svelte`, `web/src/assets/` directory (svelte.svg, vite.svg, hero.png) since they're no longer used.

- [ ] **Step 3: Verify**

```bash
cd web && bun run dev
```

Open browser — should see header bar with theme toggle. Page content depends on hash.

---

## Chunk 2: Space Manager

### Task 7: ThemeToggle component

**Files:**
- Create: `web/src/lib/components/ThemeToggle.svelte`

- [ ] **Step 1: Create ThemeToggle.svelte**

A button that:
- Shows sun icon (☀️) in dark mode, moon icon (🌙) in light mode (use Unicode, no icon library)
- Calls `theme.toggle()` on click
- Styled as a small icon button in the header

- [ ] **Step 2: Verify in browser**

Click the toggle — theme should switch and persist across refresh.

---

### Task 8: SpaceCard component

**Files:**
- Create: `web/src/lib/components/SpaceManager/SpaceCard.svelte`

- [ ] **Step 1: Create SpaceCard.svelte**

Props: `space: Space`, events: `onclick`, `ondelete`

Displays:
- Space name (h3)
- Description (truncated to 2 lines)
- Document count ("3 documents")
- "View PDFs" toggle — expands to show list of document names
- Delete button (small, top-right corner) — calls `ondelete` with confirmation (`window.confirm`)

Styling:
- Card with `var(--bg-secondary)` background, `var(--shadow)` shadow
- Hover effect (slight lift or border highlight)
- Cursor pointer on the card body (not on delete/view PDFs buttons)

---

### Task 9: CreateSpaceModal component

**Files:**
- Create: `web/src/lib/components/SpaceManager/CreateSpaceModal.svelte`

- [ ] **Step 1: Create CreateSpaceModal.svelte**

Props: `open: boolean`, events: `onclose`, `oncreate(name, description)`

A modal overlay with:
- Semi-transparent backdrop, click to close
- Centered card with:
  - Title: "Create Space"
  - Name input (required)
  - Description textarea (optional)
  - Cancel and Create buttons
- Escape key closes modal

---

### Task 10: SpaceManager page component

**Files:**
- Create: `web/src/lib/components/SpaceManager/SpaceManager.svelte`

- [ ] **Step 1: Create SpaceManager.svelte**

The landing page:
- Header area: "Spaces" title + "Create Space" button
- Grid of SpaceCard components (CSS grid, responsive: 1-3 columns based on width)
- Clicking a card navigates to `#/space/{space.id}`
- Delete removes the space from the store
- "Create Space" opens CreateSpaceModal, on submit calls `addSpace()`

- [ ] **Step 2: Wire into App.svelte**

Import and render SpaceManager for the `#/` route.

- [ ] **Step 3: Verify in browser**

```bash
cd web && bun run dev
```

Should see space cards from mock data. Create and delete should work. Clicking a card should change hash.

---

## Chunk 3: Chat View (Sidebar + Messages)

### Task 11: ConversationSidebar component

**Files:**
- Create: `web/src/lib/components/Chat/ConversationSidebar.svelte`

- [ ] **Step 1: Create ConversationSidebar.svelte**

Props: `spaceId: string`

Layout (250px wide, full height):
- Back button (← icon + "Spaces") — navigates to `#/`
- Space name displayed below back button
- "New Chat" button — calls `addConversation(spaceId)` and sets it as active
- Scrollable list of conversations for this space (from store)
- Each item shows: title, truncated, with active state highlighted using `var(--accent)`
- Clicking a conversation sets it as active via `ui.setActiveConversation(id)`

---

### Task 12: SourceTag component

**Files:**
- Create: `web/src/lib/components/Chat/SourceTag.svelte`

- [ ] **Step 1: Create SourceTag.svelte**

Props: `source: Source`

A small pill/badge:
- Text: `📄 {documentName} p.{page}`
- Background: `var(--accent)` with white text
- Border-radius: fully rounded
- Cursor: pointer
- On click: calls `openFlyout(source)` from UI store

---

### Task 13: MessageBubble component

**Files:**
- Create: `web/src/lib/components/Chat/MessageBubble.svelte`

- [ ] **Step 1: Create MessageBubble.svelte**

Props: `message: Message`

- User messages: aligned right, `var(--user-bubble)` background, rounded corners
- Assistant messages: aligned left, `var(--assistant-bubble)` background, rounded corners
- Content rendered as text (no markdown parsing needed for mock phase)
- If `message.sources` exists and non-empty: render a row of SourceTag components below the message content

---

### Task 14: MessageList component

**Files:**
- Create: `web/src/lib/components/Chat/MessageList.svelte`

- [ ] **Step 1: Create MessageList.svelte**

Props: `messages: Message[]`

- Scrollable container (flex: 1, overflow-y: auto)
- Renders MessageBubble for each message
- Auto-scrolls to bottom when messages change (use `$effect` to watch messages length and scroll)
- When empty: show a centered placeholder "Start a conversation..."

---

### Task 15: ChatInput component

**Files:**
- Create: `web/src/lib/components/Chat/ChatInput.svelte`

- [ ] **Step 1: Create ChatInput.svelte**

Events: `onsend(text: string)`

- Textarea (auto-grows up to 4 lines, then scrolls)
- Send button (→ icon or "Send" text)
- Enter sends (without shift), Shift+Enter for newline
- Disabled state while "AI is typing" (accept a `disabled: boolean` prop)
- Clears input after send

---

### Task 16: ChatView main layout + mock AI response

**Files:**
- Create: `web/src/lib/components/Chat/ChatView.svelte`

- [ ] **Step 1: Create ChatView.svelte**

Props: `spaceId: string`

Layout: horizontal flex container, full height below header.
- Left: ConversationSidebar (250px, fixed width)
- Right: flex column (chat area)
  - MessageList (flex: 1)
  - ChatInput (at bottom)

Behavior:
- On mount, load conversations for this space. If activeConversationId is set and belongs to this space, use it. Otherwise select the most recent, or create a new one.
- When user sends a message:
  1. Add user message to active conversation via store
  2. Set `isTyping = true` (disables input)
  3. After 800-1200ms random delay, generate a mock AI response:
     - Pick a random response text from a small pool of canned responses
     - Attach 1-3 random sources from the space's documents (random page numbers within pageCount)
     - Add assistant message to conversation via store
  4. Set `isTyping = false`

- [ ] **Step 2: Wire into App.svelte**

Import and render ChatView for the `#/space/:id` route, passing `spaceId`.

- [ ] **Step 3: Verify in browser**

Navigate to a space. Should see sidebar with conversations, chat area. Send a message — mock response should appear after delay with source tags.

---

## Chunk 4: PDF Flyout

### Task 17: PDF utility

**Files:**
- Create: `web/src/lib/utils/pdf.ts`

- [ ] **Step 1: Create pdf.ts**

```typescript
import * as pdfjsLib from 'pdfjs-dist';

// Set worker source — use CDN or local copy
pdfjsLib.GlobalWorkerOptions.workerSrc = `https://cdnjs.cloudflare.com/ajax/libs/pdf.js/${pdfjsLib.version}/pdf.worker.min.mjs`;

export async function renderPdfPage(
  url: string,
  pageNumber: number,
  canvas: HTMLCanvasElement,
  scale: number = 1.5
): Promise<number> {
  const pdf = await pdfjsLib.getDocument(url).promise;
  const page = await pdf.getPage(pageNumber);
  const viewport = page.getViewport({ scale });

  canvas.height = viewport.height;
  canvas.width = viewport.width;

  const ctx = canvas.getContext('2d')!;
  await page.render({ canvasContext: ctx, viewport }).promise;

  return pdf.numPages;
}
```

Returns total page count so the viewer can show prev/next bounds.

Note: The implementer should verify the pdfjs-dist worker setup works with Vite. If CDN doesn't work, copy the worker file to `web/public/` and reference it locally.

---

### Task 18: PdfViewer component

**Files:**
- Create: `web/src/lib/components/PdfFlyout/PdfViewer.svelte`

- [ ] **Step 1: Create PdfViewer.svelte**

Props: `url: string`, `page: number`, `verbatimText: string`

- A `<canvas>` element for the PDF page render
- On mount and when `url` or `page` changes, call `renderPdfPage()` and update canvas
- Below the canvas: a styled quote box showing the verbatim text with a label "Referenced text:"
- Quote box styled with left accent border, italic text, `var(--bg-tertiary)` background
- Show a loading spinner/placeholder while the page is rendering
- Track `totalPages` from the render result (expose via bindable or callback for parent to use in prev/next logic)

---

### Task 19: PdfFlyout component

**Files:**
- Create: `web/src/lib/components/PdfFlyout/PdfFlyout.svelte`

- [ ] **Step 1: Create PdfFlyout.svelte**

Reads from UI store: `ui.flyoutOpen`, `ui.selectedSource`

Uses the spaces store to resolve `source.documentId` → `Document` (to get `url`).

Layout:
- Fixed width (~400px), full height, slides in from the right with CSS transition (`transform: translateX`)
- Header bar:
  - Document name + "Page {N}" label
  - Close button (✕) — calls `closeFlyout()`
- Body (scrollable):
  - PdfViewer component with url, page, verbatimText from the selected source
- Footer:
  - Prev/Next page buttons (disabled at bounds)
  - Current page tracked locally, initialized from `source.page`

Escape key listener: calls `closeFlyout()`.

When `selectedSource` changes while flyout is open (user clicks a different source tag), reset local page to the new source's page.

---

### Task 20: Integrate PdfFlyout into ChatView

**Files:**
- Modify: `web/src/lib/components/Chat/ChatView.svelte`

- [ ] **Step 1: Add PdfFlyout to ChatView layout**

Update the ChatView layout:
- The chat area (MessageList + ChatInput) should have a CSS transition on its width/margin
- When `ui.flyoutOpen` is true, the chat area shrinks by ~400px and PdfFlyout renders on the right
- When closed, chat area expands back (smooth CSS transition, ~300ms ease)

Structure:
```
<div class="chat-layout">
  <ConversationSidebar />
  <div class="chat-area" class:flyout-open={ui.flyoutOpen}>
    <MessageList />
    <ChatInput />
  </div>
  {#if ui.flyoutOpen}
    <PdfFlyout />
  {/if}
</div>
```

- [ ] **Step 2: Verify full flow in browser**

```bash
cd web && bun run dev
```

1. Open app → see spaces
2. Click a space → see chat with conversations
3. Send a message → mock response with source tags
4. Click a source tag → flyout slides in, PDF page renders, verbatim text shown below
5. Click prev/next → pages change
6. Click a different source tag → flyout updates
7. Press Escape or close button → flyout closes, chat expands
8. Toggle theme → everything looks correct in both themes

---

## Chunk 5: Polish

### Task 21: Empty states and edge cases

**Files:**
- Modify: various components as needed

- [ ] **Step 1: Handle empty states**

- SpaceManager with no spaces: show a centered message "No spaces yet" + prominent "Create Space" button
- ConversationSidebar with no conversations: show "No conversations" text
- New conversation with no messages: show centered placeholder in MessageList

- [ ] **Step 2: Handle conversation title update**

Ensure that when the first user message is sent in a "New Chat" conversation, the title updates to the first 50 characters of the message.

- [ ] **Step 3: Verify type checking passes**

```bash
cd web && bun run check
```

- [ ] **Step 4: Verify build works**

```bash
cd web && bun run build
```

Expected: clean build with no errors.
