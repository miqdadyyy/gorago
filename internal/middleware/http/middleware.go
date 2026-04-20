package http

import (
	"github.com/miqdadyyy/gorago/internal/pkg/jwt"
)

type HttpMiddleware struct {
	jwtClient jwt.IJWTClient
}

func NewHttpMiddleware(
	jwtClient jwt.IJWTClient,
) *HttpMiddleware {
	return &HttpMiddleware{
		jwtClient: jwtClient,
	}
}
