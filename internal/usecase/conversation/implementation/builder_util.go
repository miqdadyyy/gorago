package implementation

import (
	"context"
	"fmt"
	"github.com/miqdadyyy/gorago/internal/constant"
	"github.com/miqdadyyy/gorago/internal/pkg/log"
	conversationrpm "github.com/miqdadyyy/gorago/internal/repository/conversation/models"
	spacerpm "github.com/miqdadyyy/gorago/internal/repository/space/models"
	"strings"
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
		//sb.WriteString(
		//	fmt.Sprintf(
		//		"%s: %s\n",
		//		strings.ToUpper(history.Role),
		//		history.Content,
		//	),
		//)
	}

	return sb.String()
}
