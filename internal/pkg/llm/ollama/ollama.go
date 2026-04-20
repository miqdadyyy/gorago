package ollama

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/miqdadyyy/gorago/internal/pkg/llm"
	"net/http"
	"time"
)

type OllamaLLM struct {
	baseURL    string
	httpClient *http.Client
}

func NewOllamaLLM(baseURL string) *OllamaLLM {
	return &OllamaLLM{
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: 5 * time.Minute},
	}
}

type ollamaRequest struct {
	Model   string  `json:"model"`
	Prompt  string  `json:"prompt"`
	Stream  bool    `json:"stream"`
	Options options `json:"options,omitempty"`
}

type options struct {
	Temperature float32 `json:"temperature,omitempty"`
	NumPredict  int     `json:"num_predict,omitempty"`
}

type ollamaResponse struct {
	Response        string `json:"response"`
	PromptEvalCount int    `json:"prompt_eval_count"`
	EvalCount       int    `json:"eval_count"`
	TotalDuration   int64  `json:"total_duration"`
}

func (o *OllamaLLM) Generate(ctx context.Context, payload llm.GenerateRequest) (response llm.GenerateResponse, err error) {
	body, err := json.Marshal(ollamaRequest{
		Model:  payload.Model,
		Prompt: payload.Prompt,
		Stream: false,
		Options: options{
			Temperature: payload.Temperature,
			NumPredict:  payload.MaxTokens,
		},
	})
	if err != nil {
		return response, fmt.Errorf("ollama: marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, o.baseURL+"/api/generate", bytes.NewReader(body))
	if err != nil {
		return response, fmt.Errorf("ollama: create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	start := time.Now()
	resp, err := o.httpClient.Do(req)
	if err != nil {
		return response, fmt.Errorf("ollama: do request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return response, fmt.Errorf("ollama: unexpected status %d", resp.StatusCode)
	}

	var result ollamaResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return response, fmt.Errorf("ollama: decode response: %w", err)
	}

	return llm.GenerateResponse{
		Text:         result.Response,
		InputTokens:  result.PromptEvalCount,
		OutputTokens: result.EvalCount,
		Duration:     time.Since(start),
	}, nil
}
