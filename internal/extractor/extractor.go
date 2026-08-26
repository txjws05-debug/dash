package extractor

import (
	"context"

	"github.com/chun/mem/internal/memory"
)

// Extractor converts raw text into structured Memory entries via an LLM.
type Extractor interface {
	Extract(ctx context.Context, text string, source string) ([]memory.Memory, error)
}
