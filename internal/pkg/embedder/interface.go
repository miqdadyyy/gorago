package embedder

import "context"

type IEmbedder interface {
	Embed(ctx context.Context, text string) (vectors []float32, err error)
}
