package ollama

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/client"
	"github.com/miqdadyyy/gorago/internal/pkg/config"
	"github.com/miqdadyyy/gorago/internal/pkg/embedder"
	"github.com/miqdadyyy/gorago/internal/pkg/log"
)

type OllamaEmbedder struct {
	BaseURL string
	Model   string
}

func (e *OllamaEmbedder) Embed(ctx context.Context, text string) (vectors []float32, err error) {
	logger := log.WithContext(ctx)

	requestBody := embeddingRequest{
		Model:  e.Model,
		Prompt: text,
	}

	bodyBuffer, _ := json.Marshal(requestBody)

	agent := client.New()
	agent.AddHeader("Content-Type", "application/json")

	resp, err := agent.Post(fmt.Sprintf("%s/api/embeddings", e.BaseURL), client.Config{
		Body: bodyBuffer,
	})
	if err != nil {
		logger.Errorf("failed to send request to ollama: %v", err)
		return nil, err
	}

	defer resp.Close()

	if resp.StatusCode() != fiber.StatusOK {
		logger.Errorf(
			"received non-OK response from ollama [%d], body: %s",
			resp.StatusCode(),
			resp.Body(),
		)
		return nil, fmt.Errorf("ollama: non-OK response: %d", resp.StatusCode())
	}

	var result embeddingResponse

	if err := json.Unmarshal(resp.Body(), &result); err != nil {
		logger.Errorf("failed to decode response from ollama: %v", err)
		return nil, err
	}

	return result.Embedding, nil
}

func NewOllamaEmbedder(
	cfg config.Config,
) embedder.IEmbedder {
	return &OllamaEmbedder{
		BaseURL: cfg.Embedding.Ollama.BaseURL,
		Model:   cfg.Embedding.Ollama.Model,
	}
}
