package parser

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/ledongthuc/pdf"
)

func init() {
	Register(&PDFParser{}, "pdf")
}

// PDFParser extracts text from PDF files using a pure-Go PDF reader.
type PDFParser struct{}

func (p *PDFParser) Parse(data []byte) (*Result, error) {
	// pdf.Open requires an io.ReaderAt and file size.
	reader := bytes.NewReader(data)
	size := int64(len(data))

	pdf.DebugOn = false

	pdfReader, err := pdf.NewReader(reader, size)
	if err != nil {
		return nil, fmt.Errorf("open pdf: %w", err)
	}

	var buf strings.Builder

	// Iterate through all pages and extract text.
	totalPage := pdfReader.NumPage()
	for pageNum := 1; pageNum <= totalPage; pageNum++ {
		page := pdfReader.Page(pageNum)
		if page.V.IsNull() {
			continue
		}

		text, err := page.GetPlainText(nil)
		if err != nil {
			// Some pages may fail to extract; skip them.
			continue
		}

		buf.WriteString(text)
		buf.WriteString("\n\n")
	}

	result := strings.TrimSpace(buf.String())
	lines := strings.Count(result, "\n") + 1

	return &Result{
		Text:     result,
		FileType: "pdf",
		Lines:    lines,
	}, nil
}
