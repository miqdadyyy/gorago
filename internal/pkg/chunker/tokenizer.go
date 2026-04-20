package chunker

import "github.com/pkoukk/tiktoken-go"

type Tokenizer struct {
	enc *tiktoken.Tiktoken
}

func (t *Tokenizer) CountTokens(text string) int {
	return len(t.enc.Encode(text, nil, nil))
}

func NewTokenizer() *Tokenizer {
	enc, err := tiktoken.GetEncoding("cl100k_base")
	if err != nil {
		panic(err)
	}
	return &Tokenizer{enc: enc}
}
