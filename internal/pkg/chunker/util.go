package chunker

import "strings"

func splitParagraphs(text string) []string {
	parts := strings.Split(text, "\n\n")

	var cleaned []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			cleaned = append(cleaned, p)
		}
	}

	return cleaned
}

func overlap(prev []string, overlapTokens int, tokenizer *Tokenizer) []string {
	var result []string
	total := 0

	for i := len(prev) - 1; i >= 0; i-- {
		tokens := tokenizer.CountTokens(prev[i])
		total += tokens
		result = append([]string{prev[i]}, result...)

		if total >= overlapTokens {
			break
		}
	}

	return result
}
