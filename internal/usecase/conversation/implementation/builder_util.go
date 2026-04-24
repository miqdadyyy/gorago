package implementation

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/miqdadyyy/gorago/internal/constant"
	"github.com/miqdadyyy/gorago/internal/pkg/log"
	conversationrpm "github.com/miqdadyyy/gorago/internal/repository/conversation/models"
	spacerpm "github.com/miqdadyyy/gorago/internal/repository/space/models"
)

func buildPrompt(
	ctx context.Context,
	histories []*conversationrpm.ConversationMessage,
	chunks []*spacerpm.SpaceDocumentChunk,
	query string,
) string {
	logger := log.WithContext(ctx)

	conversationContext := buildConversationContext(chunks)
	logger.Debugf("Context: %s", conversationContext)

	conversationHistory := buildConversationHistory(histories)
	logger.Debugf("History: %s", conversationHistory)

	return fmt.Sprintf(
		"%s\n\nCONTEXT:\n%s\n\nCHAT HISTORY:\n%s\n\nUSER QUESTION:\n%s\n\n",
		constant.PromptBuilderSystemInstruction,
		conversationContext,
		conversationHistory,
		query,
	)
}

func buildConversationContext(chunks []*spacerpm.SpaceDocumentChunk) string {
	var sb strings.Builder

	totalChars := 0

	for idx, chunk := range chunks {
		block := fmt.Sprintf(
			"[Source %d | Doc: %d | Page: %d]\n%s\n\n",
			idx+1,
			chunk.SpaceDocumentID,
			chunk.PageNumber,
			chunk.Content,
		)

		totalChars += len(block)

		if totalChars > constant.PromptBuilderMaxContextCharacters {
			break
		}

		sb.WriteString(block)
	}

	return sb.String()
}

func buildConversationHistory(histories []*conversationrpm.ConversationMessage) string {
	var sb strings.Builder

	startHistoryIndex := 0
	if len(histories) > constant.PromptBuilderMaxHistoryMessages {
		startHistoryIndex = len(histories) - constant.PromptBuilderMaxHistoryMessages
	}

	for _, history := range histories[startHistoryIndex:] {
		_, _ = fmt.Fprintf(&sb, "%s: %s\n", strings.ToUpper(history.Role), history.Content)
	}

	return sb.String()
}

var citationRegex = regexp.MustCompile(`\[Source (\d+)\]`)

// parseCitedSources extracts unique 1-based source indices from [Source N] citations.
func parseCitedSources(text string) map[int]bool {
	matches := citationRegex.FindAllStringSubmatch(text, -1)
	if len(matches) == 0 {
		return nil
	}
	cited := make(map[int]bool)
	for _, match := range matches {
		if idx, err := strconv.Atoi(match[1]); err == nil {
			cited[idx] = true
		}
	}
	return cited
}
