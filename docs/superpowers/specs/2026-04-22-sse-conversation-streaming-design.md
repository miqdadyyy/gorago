# SSE Conversation Streaming Design

**Date:** 2026-04-22
**Status:** Draft

## Overview

Replace the current request-response `POST /conversation/:id/message` endpoint with SSE (Server-Sent Events) streaming. The backend streams pipeline status events, LLM tokens, and a final done event. The Svelte frontend renders tokens inline as they arrive (ChatGPT-style).

## SSE Event Protocol

The server streams events using `text/event-stream` format over the existing `POST /conversation/:id/message` endpoint. The frontend uses `fetch` + `ReadableStream` to consume the stream (not `EventSource`, which only supports GET).

All `data:` fields are single-line JSON (no newlines within the JSON). This avoids needing multi-line `data:` prefixing per the SSE spec.

### Event Types

**`status`** — Pipeline phase updates shown to user before tokens flow.

```
event: status
data: {"phase": "searching"}

event: status
data: {"phase": "generating"}
```

Phases: `searching` (embedding + vector search), `generating` (LLM inference started).

**`token`** — Individual text chunks from the LLM.

```
event: token
data: {"content": "Based on"}

event: token
data: {"content": " the documents,"}
```

**`done`** — Final event with the complete saved message including metadata and references.

```
event: done
data: {"message": { "role": "system", "content": "...", "metadata": { "references": [...] }, "created_at": "...", "updated_at": "..." }}
```

The `done` event carries the authoritative saved message so the frontend can replace streamed content with the final version (including references). The `ConversationMessageItem` includes the `metadata` field with references.

**`error`** — Sent if any pipeline stage fails.

```
event: error
data: {"message": "embedding failed: connection refused"}
```

## Backend Changes

### 1. LLM Layer

**Add `GenerateStream` to `ILLM` interface** (`internal/pkg/llm/interface.go`):

```go
type ILLM interface {
    Generate(ctx context.Context, payload GenerateRequest) (GenerateResponse, error)
    GenerateStream(ctx context.Context, payload GenerateRequest) (<-chan GenerateStreamChunk, error)
}
```

**New `GenerateStreamChunk` entity** (`internal/pkg/llm/entity.go`):

```go
type GenerateStreamChunk struct {
    Content      string
    Done         bool
    InputTokens  int
    OutputTokens int
    Duration     time.Duration
    Err          error
}
```

**Ollama streaming response struct** (`internal/pkg/llm/ollama/ollama.go`):

The Ollama streaming API returns NDJSON where each line has this shape:

```go
type ollamaStreamResponse struct {
    Response       string  `json:"response"`        // partial text chunk
    Done           bool    `json:"done"`             // true on final chunk
    PromptEvalCount int    `json:"prompt_eval_count"` // only on final chunk
    EvalCount      int     `json:"eval_count"`        // only on final chunk
    TotalDuration  int64   `json:"total_duration"`    // only on final chunk (nanoseconds)
}
```

**Ollama streaming implementation:**

- Send request with `Stream: true` to Ollama API
- **Use a dedicated `http.Client` without `Timeout` for streaming requests** (the existing 5-minute `Timeout` applies to the entire request lifecycle and would kill long generations; use context-based cancellation instead)
- Read response body line-by-line with `bufio.Scanner`
- Parse each line as `ollamaStreamResponse`
- Push `GenerateStreamChunk{Content: resp.Response}` onto a **buffered channel (size 32)** per line
- On final chunk (`done: true`), set token counts and duration, then close channel
- On context cancellation or read error, push `GenerateStreamChunk{Err: err}` and close

### 2. SSE Event Entity

**New entity** (`internal/entity/conversation.go`):

```go
type SSEEventType string

const (
    SSEEventTypeStatus SSEEventType = "status"
    SSEEventTypeToken  SSEEventType = "token"
    SSEEventTypeDone   SSEEventType = "done"
    SSEEventTypeError  SSEEventType = "error"
)

type SSEEvent struct {
    Type SSEEventType
    Data any
}
```

### 3. Conversation Usecase

**Change `SendMessage` signature** (`internal/usecase/conversation/interface.go`):

```go
type IConversationUsecase interface {
    // ... existing methods unchanged ...
    SendMessage(ctx context.Context, request entity.SendMessageRequest) (<-chan entity.SSEEvent, errors.IError)
}
```

Returns a **channel and an error**. The error return handles pre-stream validation failures (conversation not found, invalid request) so the handler can return proper HTTP 400/404 status codes. If `err` is nil, the channel is valid and streaming begins. The channel uses a **buffer size of 32**.

**Implementation flow** (`internal/usecase/conversation/implementation/conversation.go`):

1. **Validate synchronously:** Fetch conversation with messages. If not found, return `nil, error` (no channel).
2. Save user message to DB. If fails, return `nil, error`.
3. Create buffered channel (size 32), launch goroutine with `defer close(ch)` and `defer recover()`.
4. **Push `status: searching`**
5. Embed query via embedder
6. Vector search for relevant chunks
7. Build RAG prompt
8. **Push `status: generating`**
9. Call `llm.GenerateStream()` to get token channel
10. Forward each `GenerateStreamChunk` as `token` event, accumulating full content
11. After stream ends: build references/metadata from matched chunks
12. Save assistant message to DB (with accumulated content + metadata)
13. **Push `done` with the full saved message**
14. Close channel (via defer)

**Error handling:** If any step in the goroutine fails, push an `error` event and close the channel (via defer). The goroutine wraps its body in `defer func() { if r := recover(); r != nil { ... push error event } }()`.

### 4. HTTP Handler

**Update `SendMessage` handler** (`internal/handler/http/conversation.go`):

- Parse and validate request (conversation ID, body)
- Call `conversationUsecase.SendMessage()` — if error returned, respond with normal JSON error (400/404)
- If channel returned, use Fiber's **`ctx.SendStreamWriter(func(w *bufio.Writer))`** to stream SSE

**Stream writer pattern:**

```go
ctx.Set("Content-Type", "text/event-stream")
ctx.Set("Cache-Control", "no-cache")
ctx.Set("Connection", "keep-alive")

return ctx.SendStreamWriter(func(w *bufio.Writer) {
    defer func() {
        if r := recover(); r != nil {
            // log panic
        }
    }()

    for event := range eventCh {
        data, _ := json.Marshal(event.Data)
        fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event.Type, data)
        if err := w.Flush(); err != nil {
            // Client disconnected — cancel the usecase context
            cancel()
            return
        }
    }
})
```

**Context lifecycle:** The handler creates a new `context.WithCancel(context.Background())` and passes it to the usecase. This is necessary because Fiber's request context (`ctx.Context()`) may be cancelled when the handler function returns, but `SendStreamWriter` runs its callback asynchronously. The handler's cancel function is called when `w.Flush()` returns an error (client disconnect).

**Client disconnect detection:** Detected via `w.Flush()` error return. There is no automatic context cancellation on disconnect — the flush error triggers manual `cancel()`.

### 5. Route

No change — stays `POST /:id/message` at the same path.

## Frontend Changes

### 1. SSE Parser Utility

**New file** (`web/src/lib/utils/sse.ts`):

Generic SSE parser for `fetch` + `ReadableStream`:

```typescript
interface SSECallbacks {
    onStatus: (phase: string) => void;
    onToken: (content: string) => void;
    onDone: (message: ConversationMessageItem) => void;
    onError: (error: string) => void;
}

function parseSSEStream(reader: ReadableStreamDefaultReader<Uint8Array>, callbacks: SSECallbacks): Promise<void>
```

- Reads chunks from the stream via `reader.read()` loop
- Decodes bytes via `TextDecoder`
- Buffers partial data, splits on `\n\n` for complete events
- Parses `event:` and `data:` fields from each event block
- Dispatches to appropriate callback
- Resolves promise when stream ends

**Stream end without `done` event:** If the stream closes without a `done` event, calls `onError("Stream ended unexpectedly")`.

### 2. API Layer

**Update `sendMessage`** (`web/src/lib/api/conversation.ts`):

```typescript
export async function sendMessageStream(
    conversationId: number,
    content: string,
    callbacks: SSECallbacks
): Promise<void> {
    const response = await fetch(`${CONVERSATION_API_URL}/${conversationId}/message`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ content }),
    });

    if (!response.ok) throw new Error('Failed to send message');
    if (!response.body) throw new Error('No response body');

    await parseSSEStream(response.body.getReader(), callbacks);
}
```

### 3. Types

**Extend `Message` type** (`web/src/lib/types/index.ts`):

```typescript
interface Message {
    // ... existing fields ...
    streaming?: boolean;
    streamingPhase?: 'searching' | 'generating';
}
```

### 4. Store

**Update `sendMessage` in conversations store** (`web/src/lib/stores/conversations.svelte.ts`):

1. Add user message optimistically (unchanged)
2. Add placeholder assistant message with `streaming: true`, empty content
3. Call `sendMessageStream` with callbacks:
   - `onStatus(phase)`: update placeholder's `streamingPhase`
   - `onToken(content)`: append to placeholder's `content`
   - `onDone(message)`: replace placeholder with mapped authoritative message, set `streaming: false`
   - `onError(err)`: set error state on placeholder, set `streaming: false`

### 5. MessageBubble Component

**Update** (`web/src/lib/components/Chat/MessageBubble.svelte`):

When `message.streaming` is true:
- Show phase indicator before content text:
  - `searching` → "Searching documents..." with subtle animation
  - `generating` → hide phase indicator, show content
- Append blinking cursor (`▊`) after last token
- Hide sources section until `streaming` is false

When `message.streaming` is false: render as before (no changes to existing behavior).

## What Stays the Same

- Database models — no schema changes
- Repository layer — no changes
- Embedding and vector search — no changes
- Prompt building (`builder_util.go`) — no changes
- Conversation list, create, detail endpoints — no changes
- Route path — `POST /:id/message` unchanged

## Error Handling

- **Pre-stream validation errors:** Returned synchronously from `SendMessage` as `errors.IError`. Handler responds with normal JSON error response (400/404).
- **Backend goroutine panic recovery:** Both the usecase goroutine and the `SendStreamWriter` callback wrap in `defer recover()`, pushing error events on panic.
- **Context cancellation / client disconnect:** Detected via `w.Flush()` error in the handler. Handler calls `cancel()` on the context passed to the usecase. The usecase goroutine checks `ctx.Done()` and exits cleanly.
- **Partial response on error:** If LLM fails mid-stream, the partially streamed content is NOT saved to DB. An error event is sent. The frontend shows error state on the placeholder message.
- **Network interruption:** Frontend detects stream end without `done` event via the SSE parser, calls `onError`. The placeholder message shows an error state.
- **Ollama HTTP client timeout:** Streaming requests use a separate `http.Client` without the 5-minute `Timeout` to avoid killing long generations. Cancellation is handled via context.
