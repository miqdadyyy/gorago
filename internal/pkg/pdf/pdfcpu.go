package pdf

import (
	"context"
	"fmt"
	"github.com/miqdadyyy/gorago/internal/pkg/log"
	"github.com/pdfcpu/pdfcpu/pkg/api"
	"os"
)

type PDFCpu struct {
}

func (p *PDFCpu) GetDocumentTotalPages(
	ctx context.Context,
	path string,
) (totalPages int, err error) {
	return api.PageCountFile(path)
}

func (p *PDFCpu) ExtractPages(
	ctx context.Context,
	path string,
) (outputPath string, err error) {
	logger := log.WithContext(ctx)
	outputPath = fmt.Sprintf("%s/", getDocumentDirectory(path))
	if err = os.MkdirAll(outputPath, os.ModePerm); err != nil {
		logger.Errorf("failed to create directory: %v", err)
		return "", err
	}

	if err = api.ExtractContentFile(path, outputPath, nil, nil); err != nil {
		logger.Errorf("failed to extract pages from PDF: %v", err)
		return "", err
	}

	return outputPath, nil
}

func NewPDFCpu() IPDF {
	return &PDFCpu{}
}
