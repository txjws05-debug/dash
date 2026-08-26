package parser

import "fmt"

// Result holds the extracted text and metadata from a parsed file.
type Result struct {
	Text     string // plain text content
	FileType string // md, txt, pdf, docx
	Lines    int    // line count
}

// Parser converts a file's raw bytes into plain text.
type Parser interface {
	Parse(data []byte) (*Result, error)
}

// Registry maps file extensions to parsers.
var Registry = map[string]Parser{}

// Register adds a parser for one or more file extensions.
func Register(p Parser, extensions ...string) {
	for _, ext := range extensions {
		Registry[ext] = p
	}
}

// ParseFile dispatches to the correct parser based on file extension.
func ParseFile(data []byte, ext string) (*Result, error) {
	p, ok := Registry[ext]
	if !ok {
		p, ok = Registry["txt"]
		if !ok {
			return nil, fmt.Errorf("no parser registered for .%s and no text fallback", ext)
		}
	}
	return p.Parse(data)
}
