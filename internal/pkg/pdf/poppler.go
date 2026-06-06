package pdf

import (
	"context"
	"fmt"
	"github.com/miqdadyyy/gorago/internal/pkg/log"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

type PDFPoppler struct {
}

func (p *PDFPoppler) GetDocumentTotalPages(
	ctx context.Context,
	path string,
) (totalPages int, err error) {
	cmd := exec.Command(
		"pdfinfo",
		path,
	)

	out, err := cmd.Output()
	if err != nil {
		return 0, fmt.Errorf(
			"pdfinfo failed: %w",
			err,
		)
	}

	lines := strings.Split(string(out), "\n")

	for _, line := range lines {

		if strings.HasPrefix(line, "Pages:") {

			fields := strings.Fields(line)

			if len(fields) < 2 {
				return 0, fmt.Errorf(
					"invalid Pages line",
				)
			}

			return strconv.Atoi(fields[1])
		}

	}

	return 0, fmt.Errorf(
		"pages field not found",
	)
}

func (p *PDFPoppler) ExtractPages(ctx context.Context, path string) (outputPath string, err error) {
	logger := log.WithContext(ctx)
	totalPages, err := p.GetDocumentTotalPages(ctx, path)
	if err != nil {
		return "", err
	}

	directoryPath := fmt.Sprintf("%s/", getDocumentDirectory(path))
	if err = os.MkdirAll(directoryPath, os.ModePerm); err != nil {
		logger.Errorf("failed to create directory: %v", err)
		return "", err
	}

	for pageNumber := 1; pageNumber <= totalPages; pageNumber++ {
		outputPagePath := fmt.Sprintf("%spage_%d.txt", directoryPath, pageNumber)
		cmd := exec.Command(
			"pdftotext",
			"-layout",
			"-enc",
			"UTF-8",
			"-f",
			fmt.Sprintf("%d", pageNumber),
			"-l",
			fmt.Sprintf("%d", pageNumber),
			path,
			outputPagePath,
		)

		out, err := cmd.Output()
		logger.Infof("pdftotext output: %s | %s", out, cmd.String())

		if err != nil {
			return "", fmt.Errorf(
				"pdftotext failed: %w",
				err,
			)
		}
	}

	return directoryPath, nil
}

func NewPDFPoppler() IPDF {
	return &PDFPoppler{}
}
