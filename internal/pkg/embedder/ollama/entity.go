package ollama

type (
	embeddingRequest struct {
		Model  string `json:"model"`
		Prompt string `json:"prompt"`
	}

	embeddingResponse struct {
		Embedding []float32 `json:"embedding"`
	}
)
