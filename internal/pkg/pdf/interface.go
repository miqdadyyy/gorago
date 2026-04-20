package pdf

import (
	"context"
	"path/filepath"
	"strings"
)

type IPDF interface {
	GetDocumentTotalPages(ctx context.Context, path string) (totalPages int, err error)
	ExtractPages(ctx context.Context, path string) (outputPath string, err error)
}

func getDocumentDirectory(path string) string {
	ext := filepath.Ext(path)
	return strings.TrimSuffix(path, ext)
}
