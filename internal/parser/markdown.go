package parser

import (
	"strings"
)

func init() {
	Register(&MarkdownParser{}, "md", "markdown")
}

// MarkdownParser extracts text from Markdown content.
// For MVP, it just returns the content as-is (Markdown is already human-readable text).
// Future: strip code blocks, inline formatting, etc. to reduce noise for the extractor.
type MarkdownParser struct{}

func (p *MarkdownParser) Parse(data []byte) (*Result, error) {
	text := string(data)
	lines := strings.Count(text, "\n") + 1

	return &Result{
		Text:     text,
		FileType: "markdown",
		Lines:    lines,
	}, nil
}
