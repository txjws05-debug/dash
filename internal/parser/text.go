package parser

import "strings"

func init() {
	Register(&TextParser{}, "txt", "")
}

// TextParser is the fallback parser for plain text files.
type TextParser struct{}

func (p *TextParser) Parse(data []byte) (*Result, error) {
	text := string(data)
	lines := strings.Count(text, "\n") + 1

	return &Result{
		Text:     text,
		FileType: "text",
		Lines:    lines,
	}, nil
}
