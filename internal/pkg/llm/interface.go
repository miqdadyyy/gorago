package llm

import "context"

type ILLM interface {
	Generate(ctx context.Context, payload GenerateRequest) (response GenerateResponse, err error)
}
