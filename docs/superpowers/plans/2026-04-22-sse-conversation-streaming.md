# SSE Conversation Streaming Implementation Plan

> **For agentic workers:** REQUIRED: Use superpowers:subagent-driven-development (if subagents available) or superpowers:executing-plans to implement this plan. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the blocking request-response chat endpoint with SSE streaming that streams pipeline status and LLM tokens to the Svelte frontend in real time.

**Architecture:** The Ollama LLM client gets a new `GenerateStream` method returning a channel of text chunks. The conversation usecase's `SendMessage` returns a channel of SSE events (status, token, done, error). The Fiber handler reads the channel and flushes SSE-formatted text via `SendStreamWriter`. The Svelte frontend uses `fetch` + `ReadableStream` to parse events and update the UI reactively.

**Tech Stack:** Go (Fiber v3, Ollama API), Svelte 5 (runes), SSE over POST via fetch ReadableStream

**Spec:** `docs/superpowers/specs/2026-04-22-sse-conversation-streaming-design.md`

---

## Chunk 1: Backend — LLM Streaming Layer

### Task 1: Add `GenerateStreamChunk` entity

**Files:**
- Modify: `internal/pkg/llm/entity.go`

- [ ] **Step 1: Add the `GenerateStreamChunk` struct**

Add to `internal/pkg/llm/entity.go`:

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

Add it **after** the closing `)` of the existing grouped `type ( ... )` block (after line 20), as a standalone type declaration.

- [ ] **Step 2: Verify it compiles**

Run: `cd /home/miqdad/Projects/personal/gorago && go build ./internal/pkg/llm/...`
Expected: Success, no errors.

---

### Task 2: Add `GenerateStream` to `ILLM` interface

**Files:**
- Modify: `internal/pkg/llm/interface.go`

- [ ] **Step 1: Add `GenerateStream` method to the interface**

Update `internal/pkg/llm/interface.go` to:

```go
package llm

import "context"

type ILLM interface {
	Generate(ctx context.Context, payload GenerateRequest) (response GenerateResponse, err error)
	GenerateStream(ctx context.Context, payload GenerateRequest) (<-chan GenerateStreamChunk, error)
}
```

- [ ] **Step 2: Verify it compiles (expect failure — Ollama doesn't implement it yet)**

Run: `cd /home/miqdad/Projects/personal/gorago && go build ./internal/pkg/llm/ollama/...`
Expected: Compilation error — `OllamaLLM` does not implement `ILLM` (missing `GenerateStream`).

---

### Task 3: Implement `GenerateStream` in Ollama client

**Files:**
- Modify: `internal/pkg/llm/ollama/ollama.go`

- [ ] **Step 1: Add the streaming response struct and streaming HTTP client**

Add after the existing `ollamaResponse` struct (around line 43):

```go
type ollamaStreamResponse struct {
	Response        string `json:"response"`
	Done            bool   `json:"done"`
	PromptEvalCount int    `json:"prompt_eval_count"`
	EvalCount       int    `json:"eval_count"`
	TotalDuration   int64  `json:"total_duration"`
}
```

Add a `streamHTTPClient` field to the `OllamaLLM` struct:

```go
type OllamaLLM struct {
	cfg              config.OllamaConfig
	httpClient       *http.Client
	streamHTTPClient *http.Client
}
```

Update `NewOllamaLLM` to initialize the stream client (no timeout — uses context cancellation):

```go
func NewOllamaLLM(cfg config.OllamaConfig) *OllamaLLM {
	return &OllamaLLM{
		cfg:              cfg,
		httpClient:       &http.Client{Timeout: 5 * time.Minute},
		streamHTTPClient: &http.Client{},
	}
}
```

- [ ] **Step 2: Add imports for `bufio`**

Add `"bufio"` to the import block.

- [ ] **Step 3: Implement `GenerateStream` method**

Add after the existing `Generate` method:

```go
func (o *OllamaLLM) GenerateStream(
	ctx context.Context,
	payload llm.GenerateRequest,
) (<-chan llm.GenerateStreamChunk, error) {
	if payload.Model == "" {
		payload.Model = o.cfg.Model
	}

	if payload.Temperature == 0 {
		payload.Temperature = o.cfg.Temperature
	}

	if payload.MaxTokens == 0 {
		payload.MaxTokens = o.cfg.MaxTokens
	}

	body, err := json.Marshal(ollamaRequest{
		Model:  payload.Model,
		Prompt: payload.Prompt,
		Stream: true,
		Options: options{
			Temperature: payload.Temperature,
			NumPredict:  payload.MaxTokens,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("ollama: marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		o.cfg.BaseURL+"/api/generate",
		bytes.NewReader(body),
	)
	if err != nil {
		return nil, fmt.Errorf("ollama: create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := o.streamHTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("ollama: do request: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("ollama: unexpected status %d", resp.StatusCode)
	}

	ch := make(chan llm.GenerateStreamChunk, 32)

	go func() {
		defer close(ch)
		defer resp.Body.Close()

		scanner := bufio.NewScanner(resp.Body)
		for scanner.Scan() {
			select {
			case <-ctx.Done():
				ch <- llm.GenerateStreamChunk{Err: ctx.Err()}
				return
			default:
			}

			var streamResp ollamaStreamResponse
			if err := json.Unmarshal(scanner.Bytes(), &streamResp); err != nil {
				ch <- llm.GenerateStreamChunk{Err: fmt.Errorf("ollama: decode stream chunk: %w", err)}
				return
			}

			chunk := llm.GenerateStreamChunk{
				Content: streamResp.Response,
				Done:    streamResp.Done,
			}

			if streamResp.Done {
				chunk.InputTokens = streamResp.PromptEvalCount
				chunk.OutputTokens = streamResp.EvalCount
				chunk.Duration = time.Duration(streamResp.TotalDuration) * time.Nanosecond
			}

			ch <- chunk
		}

		if err := scanner.Err(); err != nil {
			ch <- llm.GenerateStreamChunk{Err: fmt.Errorf("ollama: read stream: %w", err)}
		}
	}()

	return ch, nil
}
```

- [ ] **Step 4: Verify it compiles**

Run: `cd /home/miqdad/Projects/personal/gorago && go build ./internal/pkg/llm/...`
Expected: Success.

---

## Chunk 2: Backend — SSE Entity & Usecase

### Task 4: Add SSE event types to entity

**Files:**
- Modify: `internal/entity/conversation.go`

- [ ] **Step 1: Add SSE event types**

Add at the bottom of `internal/entity/conversation.go`, after the existing type block:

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

- [ ] **Step 2: Remove the now-unused `SendMessageResponse` struct**

Delete the `SendMessageResponse` struct (lines 48-50 of `internal/entity/conversation.go`):

```go
	SendMessageResponse struct {
		Message conversationucm.ConversationMessageItem `json:"message"`
	}
```

Also remove the `conversationucm` import from this file if it becomes unused (it's only used by `SendMessageResponse` and `GetConversationDetailResponse` — check if `GetConversationDetailResponse` still uses it; it does, so keep the import).

- [ ] **Step 3: Verify it compiles**

Run: `cd /home/miqdad/Projects/personal/gorago && go build ./internal/entity/...`
Expected: Success.

---

### Task 5: Update `IConversationUsecase` interface

**Files:**
- Modify: `internal/usecase/conversation/interface.go`

- [ ] **Step 1: Change `SendMessage` return type**

Update `SendMessage` in the interface from:

```go
SendMessage(
    ctx context.Context,
    request entity.SendMessageRequest,
) (response entity.SendMessageResponse, errs errors.IError)
```

To:

```go
SendMessage(
    ctx context.Context,
    request entity.SendMessageRequest,
) (<-chan entity.SSEEvent, errors.IError)
```

- [ ] **Step 2: Verify it compiles (expect failures in usecase impl and handler)**

Run: `cd /home/miqdad/Projects/personal/gorago && go build ./internal/usecase/conversation/... 2>&1 | head -20`
Expected: Compilation errors — implementation doesn't match the new interface.

---

### Task 6: Rewrite `SendMessage` usecase implementation

**Files:**
- Modify: `internal/usecase/conversation/implementation/conversation.go`

- [ ] **Step 1: Replace the `SendMessage` method**

Replace the entire `SendMessage` method (lines 112-231) with the streaming version:

```go
func (u *ConversationUsecase) SendMessage(
	ctx context.Context,
	request entity.SendMessageRequest,
) (<-chan entity.SSEEvent, errors.IError) {
	logger := log.WithContext(ctx)

	// Validate synchronously — fetch conversation
	conversation, err := u.conversationRepository.GetConversationByID(
		ctx,
		request.ConversationID,
		repository.WithPreload("Messages"),
	)
	if err != nil {
		logger.Errorf("failed to get conversation: %v", err)
		return nil, errors.New(fiber.StatusInternalServerError, err)
	}

	// Save user message synchronously
	conversationMessage := conversationrpm.ConversationMessage{
		SpaceID:        conversation.SpaceID,
		ConversationID: conversation.ID,
		Role:           constant.ConversationRoleUser,
		Content:        request.Content,
	}

	if err = u.conversationMessageRepository.CreateNewConversationMessage(ctx, &conversationMessage); err != nil {
		logger.Errorf("create conversation message error: %s", err.Error())
		return nil, errors.New(fiber.StatusInternalServerError, err)
	}

	ch := make(chan entity.SSEEvent, 32)

	go func() {
		defer close(ch)
		defer func() {
			if r := recover(); r != nil {
				logger.Errorf("panic in SendMessage goroutine: %v", r)
				ch <- entity.SSEEvent{
					Type: entity.SSEEventTypeError,
					Data: map[string]string{"message": fmt.Sprintf("internal error: %v", r)},
				}
			}
		}()

		// Phase: searching
		ch <- entity.SSEEvent{
			Type: entity.SSEEventTypeStatus,
			Data: map[string]string{"phase": "searching"},
		}

		vectorQuery, err := u.embedder.Embed(ctx, request.Content)
		if err != nil {
			logger.Errorf("failed to embed query: %v", err)
			ch <- entity.SSEEvent{
				Type: entity.SSEEventTypeError,
				Data: map[string]string{"message": fmt.Sprintf("embedding failed: %v", err)},
			}
			return
		}

		spaceDocumentChunks, err := u.spaceDocumentChunkRepository.GetSpaceDocumentChunkByVector(
			ctx,
			spacerpm.GetSpaceDocumentByVectorPayload{
				Vector:     vectorQuery,
				SpaceID:    null.IntFrom(conversation.SpaceID),
				ScoreLimit: null.FloatFrom(0.5),
			},
		)
		if err != nil {
			logger.Errorf("failed to get space document chunks: %v", err)
			ch <- entity.SSEEvent{
				Type: entity.SSEEventTypeError,
				Data: map[string]string{"message": fmt.Sprintf("search failed: %v", err)},
			}
			return
		}

		prompt := buildPrompt(ctx, conversation.Messages, spaceDocumentChunks, request.Content)

		// Phase: generating
		ch <- entity.SSEEvent{
			Type: entity.SSEEventTypeStatus,
			Data: map[string]string{"phase": "generating"},
		}

		tokenCh, err := u.llm.GenerateStream(ctx, llm.GenerateRequest{
			Prompt: prompt,
			Stream: true,
		})
		if err != nil {
			logger.Errorf("failed to start LLM stream: %v", err)
			ch <- entity.SSEEvent{
				Type: entity.SSEEventTypeError,
				Data: map[string]string{"message": fmt.Sprintf("generation failed: %v", err)},
			}
			return
		}

		// Stream tokens, accumulate full content
		var fullContent strings.Builder
		for chunk := range tokenCh {
			if chunk.Err != nil {
				logger.Errorf("LLM stream error: %v", chunk.Err)
				ch <- entity.SSEEvent{
					Type: entity.SSEEventTypeError,
					Data: map[string]string{"message": fmt.Sprintf("generation error: %v", chunk.Err)},
				}
				return
			}

			if chunk.Content != "" {
				fullContent.WriteString(chunk.Content)
				ch <- entity.SSEEvent{
					Type: entity.SSEEventTypeToken,
					Data: map[string]string{"content": chunk.Content},
				}
			}
		}

		// Build references from matched chunks
		llmMessageResponse := conversationrpm.ConversationMessage{
			SpaceID:        conversation.SpaceID,
			ConversationID: conversation.ID,
			Role:           constant.ConversationRoleSystem,
			Content:        fullContent.String(),
			Metadata: conversationrpm.ConversationMessageMetadata{
				References: make([]conversationrpm.ConversationMessageMetadataReference, 0),
			},
		}

		documentIDs := make([]int64, 0)
		spaceDocumentMap := make(map[int64]*spacerpm.SpaceDocument)
		for _, spaceDocumentChunk := range spaceDocumentChunks {
			documentIDs = append(documentIDs, spaceDocumentChunk.SpaceDocumentID)
		}

		spaceDocuments, err := u.spaceDocumentRepository.GetSpaceDocuments(
			ctx,
			spacerpm.GetSpaceDocumentPayload{
				SpaceDocumentIDs: documentIDs,
			},
		)
		if err != nil {
			logger.Errorf("failed to get space documents: %v", err)
			ch <- entity.SSEEvent{
				Type: entity.SSEEventTypeError,
				Data: map[string]string{"message": fmt.Sprintf("failed to build references: %v", err)},
			}
			return
		}

		for _, spaceDocument := range spaceDocuments {
			spaceDocumentMap[spaceDocument.ID] = spaceDocument
		}

		for _, spaceDocumentChunk := range spaceDocumentChunks {
			llmMessageResponse.Metadata.References = append(
				llmMessageResponse.Metadata.References,
				conversationrpm.ConversationMessageMetadataReference{
					PageNumber:   spaceDocumentChunk.PageNumber,
					VerbatimText: spaceDocumentChunk.Content,
					DocumentURL: u.s3Client.GetObjectURL(
						ctx,
						spaceDocumentMap[spaceDocumentChunk.SpaceDocumentID].FilePath,
					),
				},
			)
		}

		if err = u.conversationMessageRepository.CreateNewConversationMessage(ctx, &llmMessageResponse); err != nil {
			logger.Errorf("create conversation message error: %s", err.Error())
			ch <- entity.SSEEvent{
				Type: entity.SSEEventTypeError,
				Data: map[string]string{"message": fmt.Sprintf("failed to save message: %v", err)},
			}
			return
		}

		// Send done event with full message
		ch <- entity.SSEEvent{
			Type: entity.SSEEventTypeDone,
			Data: map[string]any{
				"message": conversationucm.ConversationMessageItem{
					Role:      llmMessageResponse.Role,
					Content:   llmMessageResponse.Content,
					Metadata:  llmMessageResponse.Metadata,
					CreatedAt: llmMessageResponse.CreatedAt,
					UpdatedAt: llmMessageResponse.UpdatedAt,
				},
			},
		}

		logger.Info("LLM streaming response completed")
	}()

	return ch, nil
}
```

- [ ] **Step 2: Add missing imports**

Make sure the imports include `"fmt"` and `"strings"` (both should already be present via `builder_util.go` in the same package, but `fmt` may need to be added to this file's imports). Also ensure `"github.com/miqdadyyy/gorago/internal/entity"` is imported.

Check the import block and add any missing ones. The full import block should be:

```go
import (
	"context"
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/guregu/null/v5"
	"github.com/miqdadyyy/gorago/internal/constant"
	"github.com/miqdadyyy/gorago/internal/entity"
	"github.com/miqdadyyy/gorago/internal/pkg/embedder"
	"github.com/miqdadyyy/gorago/internal/pkg/errors"
	"github.com/miqdadyyy/gorago/internal/pkg/llm"
	"github.com/miqdadyyy/gorago/internal/pkg/log"
	"github.com/miqdadyyy/gorago/internal/pkg/repository"
	"github.com/miqdadyyy/gorago/internal/pkg/storage"
	conversationrp "github.com/miqdadyyy/gorago/internal/repository/conversation"
	conversationrpm "github.com/miqdadyyy/gorago/internal/repository/conversation/models"
	spacerp "github.com/miqdadyyy/gorago/internal/repository/space"
	spacerpm "github.com/miqdadyyy/gorago/internal/repository/space/models"
	conversationuc "github.com/miqdadyyy/gorago/internal/usecase/conversation"
	conversationucm "github.com/miqdadyyy/gorago/internal/usecase/conversation/models"
)
```

- [ ] **Step 3: Verify usecase compiles**

Run: `cd /home/miqdad/Projects/personal/gorago && go build ./internal/usecase/conversation/...`
Expected: Success.

---

## Chunk 3: Backend — HTTP Handler

### Task 7: Update `SendMessage` HTTP handler to stream SSE

**Files:**
- Modify: `internal/handler/http/conversation.go`

- [ ] **Step 1: Add required imports**

Update the import block to include:

```go
import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/miqdadyyy/gorago/internal/entity"
	"github.com/miqdadyyy/gorago/internal/pkg/response"
)
```

- [ ] **Step 2: Replace the `SendMessage` handler**

Replace the entire `SendMessage` function (lines 100-134) with:

```go
// SendMessage godoc
// @Summary Send a message to a conversation (SSE streaming)
// @Description Send a message and receive streaming SSE response with status updates and tokens
// @Tags Conversation
// @Accept json
// @Produce text/event-stream
// @Param id path int64 true "Conversation ID"
// @Param request body entity.SendMessageRequest true "Send message request"
// @Success 200 {string} string "SSE event stream"
// @Failure 400 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/conversation/{id}/message [post]
func (h *Handler) SendMessage(ctx fiber.Ctx) error {
	conversationID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return response.New(http.StatusBadRequest, "Invalid conversation ID", nil).Render(ctx)
	}

	var reqBody entity.SendMessageRequest
	if err := ctx.Bind().Body(&reqBody); err != nil {
		return response.New(http.StatusBadRequest, "Invalid request body", nil).Render(ctx)
	}

	req := entity.SendMessageRequest{
		ConversationID: conversationID,
		Content:        reqBody.Content,
	}

	// Create independent context — Fiber's request context may be cancelled
	// when the handler returns, but SendStreamWriter runs asynchronously.
	streamCtx, cancel := context.WithCancel(context.Background())

	eventCh, errs := h.conversationUsecase.SendMessage(streamCtx, req)
	if errs != nil {
		cancel()
		return response.New(errs.GetHttpCode(), errs.GetMessage(), nil).Render(ctx)
	}

	ctx.Set("Content-Type", "text/event-stream")
	ctx.Set("Cache-Control", "no-cache")
	ctx.Set("Connection", "keep-alive")

	return ctx.SendStreamWriter(func(w *bufio.Writer) {
		defer cancel()
		defer func() {
			if r := recover(); r != nil {
				// Log panic but can't send to client at this point
				_ = r
			}
		}()

		for event := range eventCh {
			data, _ := json.Marshal(event.Data)
			fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event.Type, data)
			if err := w.Flush(); err != nil {
				// Client disconnected
				return
			}
		}
	})
}
```

- [ ] **Step 3: Verify full backend compiles**

Run: `cd /home/miqdad/Projects/personal/gorago && go build ./...`
Expected: Success (or only unrelated errors from other packages).

---

## Chunk 4: Frontend — SSE Parser & API

### Task 8: Create SSE parser utility

**Files:**
- Create: `web/src/lib/utils/sse.ts`

- [ ] **Step 1: Create the SSE parser**

Create `web/src/lib/utils/sse.ts`:

```typescript
import type { ConversationMessageItem } from '../types/index.js';

export interface SSECallbacks {
  onStatus: (phase: string) => void;
  onToken: (content: string) => void;
  onDone: (message: ConversationMessageItem) => void;
  onError: (error: string) => void;
}

export async function parseSSEStream(
  reader: ReadableStreamDefaultReader<Uint8Array>,
  callbacks: SSECallbacks,
): Promise<void> {
  const decoder = new TextDecoder();
  let buffer = '';
  let receivedDone = false;

  try {
    while (true) {
      const { done, value } = await reader.read();
      if (done) break;

      buffer += decoder.decode(value, { stream: true });

      // Split on double newline to get complete events
      const parts = buffer.split('\n\n');
      // Last part may be incomplete — keep it in the buffer
      buffer = parts.pop() ?? '';

      for (const part of parts) {
        if (!part.trim()) continue;

        let eventType = '';
        let eventData = '';

        for (const line of part.split('\n')) {
          if (line.startsWith('event: ')) {
            eventType = line.slice(7).trim();
          } else if (line.startsWith('data: ')) {
            eventData = line.slice(6);
          }
        }

        if (!eventType || !eventData) continue;

        try {
          const parsed = JSON.parse(eventData);

          switch (eventType) {
            case 'status':
              callbacks.onStatus(parsed.phase);
              break;
            case 'token':
              callbacks.onToken(parsed.content);
              break;
            case 'done':
              receivedDone = true;
              callbacks.onDone(parsed.message);
              break;
            case 'error':
              callbacks.onError(parsed.message);
              break;
          }
        } catch {
          callbacks.onError(`Failed to parse SSE data: ${eventData}`);
        }
      }
    }
  } finally {
    reader.releaseLock();
  }

  if (!receivedDone) {
    callbacks.onError('Stream ended unexpectedly');
  }
}
```

- [ ] **Step 2: Verify no syntax errors**

Run: `cd /home/miqdad/Projects/personal/gorago/web && npx tsc --noEmit src/lib/utils/sse.ts 2>&1 | head -20`
Expected: Success or only unrelated type errors.

---

### Task 9: Update API layer with `sendMessageStream`

**Files:**
- Modify: `web/src/lib/api/conversation.ts`

- [ ] **Step 1: Add the streaming import and function**

Add import at the top of `web/src/lib/api/conversation.ts`:

```typescript
import type { SSECallbacks } from '../utils/sse.js';
import { parseSSEStream } from '../utils/sse.js';
```

Replace the existing `sendMessage` function (lines 32-44) with:

```typescript
export async function sendMessageStream(
  conversationId: number,
  content: string,
  callbacks: SSECallbacks,
): Promise<void> {
  const response = await fetch(`${CONVERSATION_API_URL}/${conversationId}/message`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({ content }),
  });
  if (!response.ok) {
    throw new Error('Failed to send message');
  }
  if (!response.body) {
    throw new Error('No response body for streaming');
  }

  await parseSSEStream(response.body.getReader(), callbacks);
}
```

Also remove `SendMessageResponse` from the type import at line 1 since it's no longer used by the API function (the store will use `ConversationMessageItem` from the `done` event directly). The updated import:

```typescript
import type { ApiResponse, GetConversationListResponse, CreateConversationResponse, GetConversationDetailResponse } from '../types/index.js';
```

---

## Chunk 5: Frontend — Types, Store & UI

### Task 10: Extend `Message` type with streaming fields

**Files:**
- Modify: `web/src/lib/types/index.ts`

- [ ] **Step 1: Add streaming fields to `Message` interface**

In `web/src/lib/types/index.ts`, update the `Message` interface (around line 194) from:

```typescript
export interface Message {
    role: 'user' | 'assistant';
    content: string;
    sources?: Source[];
    createdAt: Date;
}
```

To:

```typescript
export interface Message {
    role: 'user' | 'assistant';
    content: string;
    sources?: Source[];
    createdAt: Date;
    streaming?: boolean;
    streamingPhase?: 'searching' | 'generating';
}
```

---

### Task 11: Update conversations store for streaming

**Files:**
- Modify: `web/src/lib/stores/conversations.svelte.ts`

- [ ] **Step 1: Update import**

Change the import of the API module. Replace:

```typescript
import * as api from '../api/conversation.js';
```

With:

```typescript
import { getConversationList, createConversation, getConversationDetail, sendMessageStream } from '../api/conversation.js';
```

Also update all `api.getConversationList(...)` calls to `getConversationList(...)`, `api.createConversation(...)` to `createConversation(...)`, `api.getConversationDetail(...)` to `getConversationDetail(...)`.

- [ ] **Step 2: Replace the `sendMessage` method**

Replace the `sendMessage` method (lines 81-107) with:

```typescript
  async sendMessage(conversationId: number, content: string): Promise<Message | null> {
    const conversation = conversationList.find((c) => c.id === conversationId);
    if (!conversation) return null;

    // Add user message locally
    const userMessage: Message = {
      role: 'user',
      content,
      createdAt: new Date(),
    };
    conversation.messages.push(userMessage);

    // Update title on first user message
    if (conversation.messages.filter((m) => m.role === 'user').length === 1) {
      conversation.title = content.length > 50 ? content.slice(0, 50) + '...' : content;
    }

    // Add placeholder assistant message — push first, then get the
    // proxied reference from the array so Svelte 5 reactivity works.
    conversation.messages.push({
      role: 'assistant',
      content: '',
      createdAt: new Date(),
      streaming: true,
      streamingPhase: 'searching',
    });
    const placeholder = conversation.messages[conversation.messages.length - 1];

    try {
      await sendMessageStream(conversationId, content, {
        onStatus(phase) {
          placeholder.streamingPhase = phase as 'searching' | 'generating';
        },
        onToken(tokenContent) {
          placeholder.content += tokenContent;
        },
        onDone(message) {
          // Replace placeholder with authoritative message
          const mapped = mapConversationMessage(message);
          placeholder.content = mapped.content;
          placeholder.sources = mapped.sources;
          placeholder.createdAt = mapped.createdAt;
          placeholder.streaming = false;
          placeholder.streamingPhase = undefined;
        },
        onError(errorMsg) {
          placeholder.content = placeholder.content || `Error: ${errorMsg}`;
          placeholder.streaming = false;
          placeholder.streamingPhase = undefined;
          error = errorMsg;
        },
      });
      return placeholder;
    } catch (e: any) {
      placeholder.content = placeholder.content || `Error: ${e.message}`;
      placeholder.streaming = false;
      placeholder.streamingPhase = undefined;
      error = e.message;
      return null;
    }
  },
```

- [ ] **Step 3: Verify the store compiles**

Run: `cd /home/miqdad/Projects/personal/gorago/web && npx tsc --noEmit 2>&1 | head -20`
Expected: Success or only unrelated errors.

---

### Task 12: Update `MessageBubble` component for streaming UI

**Files:**
- Modify: `web/src/lib/components/Chat/MessageBubble.svelte`

- [ ] **Step 1: Replace the entire component**

Replace `web/src/lib/components/Chat/MessageBubble.svelte` with:

```svelte
<script lang="ts">
  import type { Message } from '../../types/index.js';
  import { parseMarkdown } from '../../utils/markdown.js';
  import SourceTag from './SourceTag.svelte';

  let { message }: { message: Message } = $props();

  let isUser = $derived(message.role === 'user');
  let hasSources = $derived(!message.streaming && message.sources && message.sources.length > 0);
  let htmlContent = $derived(parseMarkdown(message.content));
  let isSearching = $derived(message.streaming && message.streamingPhase === 'searching');
  let isStreaming = $derived(message.streaming ?? false);
</script>

<div class="bubble-row" class:user={isUser} class:assistant={!isUser}>
  <div class="bubble" class:user-bubble={isUser} class:assistant-bubble={!isUser}>
    {#if isSearching}
      <div class="streaming-status">
        <span class="dot-pulse"></span>
        Searching documents...
      </div>
    {/if}
    {#if message.content}
      <div class="content">{@html htmlContent}{#if isStreaming && !isSearching}<span class="cursor">▊</span>{/if}</div>
    {/if}
    {#if hasSources && message.sources}
      <div class="sources">
        {#each message.sources as source, i (source.documentUrl + '-' + source.pageNumber + '-' + i)}
          <SourceTag {source} />
        {/each}
      </div>
    {/if}
  </div>
</div>

<style>
  .bubble-row {
    display: flex;
    padding: 0.25rem 1rem;
  }

  .bubble-row.user {
    justify-content: flex-end;
  }

  .bubble-row.assistant {
    justify-content: flex-start;
  }

  .bubble {
    max-width: 70%;
    padding: 0.75rem 1rem;
    border-radius: 1rem;
    word-wrap: break-word;
  }

  .user-bubble {
    background: var(--user-bubble);
    border-bottom-right-radius: 0.25rem;
  }

  .assistant-bubble {
    background: var(--assistant-bubble);
    border-bottom-left-radius: 0.25rem;
  }

  .content {
    font-size: 0.9375rem;
    line-height: 1.5;
    color: var(--text-primary);
  }

  .content :global(p) {
    margin: 0 0 0.5em;
  }

  .content :global(p:last-child) {
    margin-bottom: 0;
  }

  .content :global(ul),
  .content :global(ol) {
    margin: 0.25em 0;
    padding-left: 1.5em;
  }

  .content :global(li) {
    margin-bottom: 0.15em;
  }

  .content :global(code) {
    background: rgba(0, 0, 0, 0.15);
    padding: 0.1em 0.35em;
    border-radius: 3px;
    font-size: 0.85em;
  }

  .content :global(pre) {
    background: rgba(0, 0, 0, 0.15);
    padding: 0.75em;
    border-radius: 6px;
    overflow-x: auto;
    margin: 0.5em 0;
  }

  .content :global(pre code) {
    background: none;
    padding: 0;
  }

  .content :global(strong) {
    font-weight: 600;
  }

  .content :global(blockquote) {
    border-left: 3px solid var(--accent);
    margin: 0.5em 0;
    padding: 0.25em 0.75em;
    color: var(--text-secondary);
  }

  .content :global(h1),
  .content :global(h2),
  .content :global(h3),
  .content :global(h4) {
    margin: 0.5em 0 0.25em;
    line-height: 1.3;
  }

  .sources {
    display: flex;
    flex-wrap: wrap;
    gap: 0.375rem;
    margin-top: 0.5rem;
  }

  .streaming-status {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    font-size: 0.8125rem;
    color: var(--text-secondary);
    padding-bottom: 0.25rem;
  }

  .cursor {
    animation: blink 1s step-end infinite;
    color: var(--text-secondary);
    font-weight: 300;
  }

  @keyframes blink {
    50% { opacity: 0; }
  }

  .dot-pulse {
    display: inline-block;
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: var(--accent);
    animation: pulse 1.4s ease-in-out infinite;
  }

  @keyframes pulse {
    0%, 80%, 100% { opacity: 0.3; transform: scale(0.8); }
    40% { opacity: 1; transform: scale(1); }
  }
</style>
```

---

### Task 13: Update `ChatView` to not block on `isTyping` during streaming

**Files:**
- Modify: `web/src/lib/components/Chat/ChatView.svelte`

- [ ] **Step 1: Remove the isTyping blocking pattern**

The current `handleSend` sets `isTyping = true` and awaits the full response. With streaming, the placeholder message handles the UI state. Update the `handleSend` function and `isTyping` logic:

Replace (lines 36-42):

```typescript
  async function handleSend(text: string) {
    if (!ui.activeConversationId) return;

    isTyping = true;
    await conversations.sendMessage(ui.activeConversationId, text);
    isTyping = false;
  }
```

With:

```typescript
  async function handleSend(text: string) {
    if (!ui.activeConversationId) return;

    isTyping = true;
    try {
      await conversations.sendMessage(ui.activeConversationId, text);
    } finally {
      isTyping = false;
    }
  }
```

This keeps the input disabled during streaming (which is correct — you shouldn't send a new message while one is streaming), but handles errors gracefully via try/finally.

---

### Task 14: Build verification

- [ ] **Step 1: Verify backend compiles**

Run: `cd /home/miqdad/Projects/personal/gorago && go build ./...`
Expected: Success.

- [ ] **Step 2: Verify frontend builds**

Run: `cd /home/miqdad/Projects/personal/gorago/web && npm run build`
Expected: Success.
