package llm

import "time"

type (
	GenerateRequest struct {
		Prompt      string
		Temperature float32
		MaxTokens   int
		Model       string
		Stream      bool
	}

	GenerateResponse struct {
		Text         string
		InputTokens  int
		OutputTokens int
		Duration     time.Duration
	}
)
