package chunker

import (
	"github.com/miqdadyyy/gorago/internal/pkg/config"
	"strings"
)

type Chunker struct {
	config    config.ChunkerConfig
	tokenizer *Tokenizer
}

type Chunk struct {
	Index      int
	PageNumber int
	Content    string
	TokenCount int
}

func (c *Chunker) ChunkPage(pageNumber int, pageText string) (chunks []Chunk, err error) {
	chunks = make([]Chunk, 0)
	paragraphs := splitParagraphs(pageText)

	var buffers []string
	index := 0

	for _, paragraph := range paragraphs {
		buffers = append(buffers, paragraph)
		text := strings.Join(buffers, "\n\n")
		tokenCount := c.tokenizer.CountTokens(text)

		if tokenCount > c.config.MaxTokens {
			last := buffers[:len(buffers)-1]
			if len(last) > 0 {
				content := strings.Join(last, "\n\n")

				chunks = append(chunks, Chunk{
					Index:      index,
					PageNumber: pageNumber,
					Content:    content,
					TokenCount: c.tokenizer.CountTokens(content),
				})

				index++

				buffers = overlap(last, c.config.Overlap, c.tokenizer)
			}
		}
	}

	if len(buffers) > 0 {
		content := strings.Join(buffers, "\n\n")
		chunks = append(chunks, Chunk{
			Index:      index,
			PageNumber: pageNumber,
			Content:    content,
			TokenCount: c.tokenizer.CountTokens(content),
		})
	}

	return chunks, nil
}

func NewChunker(tokenizer *Tokenizer, cfg config.Config) *Chunker {
	return &Chunker{
		tokenizer: tokenizer,
		config:    cfg.Chunker,
	}
}
