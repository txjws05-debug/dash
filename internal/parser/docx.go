package parser

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"strings"
)

func init() {
	Register(&DocxParser{}, "docx")
}

// DocxParser extracts text from DOCX files.
// DOCX is a ZIP archive containing XML files; the main content is in word/document.xml.
type DocxParser struct{}

func (p *DocxParser) Parse(data []byte) (*Result, error) {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("open docx zip: %w", err)
	}

	var documentXML []byte
	for _, f := range reader.File {
		if f.Name == "word/document.xml" {
			rc, err := f.Open()
			if err != nil {
				return nil, fmt.Errorf("open document.xml: %w", err)
			}
			var buf bytes.Buffer
			if _, err := buf.ReadFrom(rc); err != nil {
				rc.Close()
				return nil, fmt.Errorf("read document.xml: %w", err)
			}
			rc.Close()
			documentXML = buf.Bytes()
			break
		}
	}

	if documentXML == nil {
		return nil, fmt.Errorf("word/document.xml not found in docx archive")
	}

	text, err := extractTextFromDocxXML(documentXML)
	if err != nil {
		return nil, fmt.Errorf("parse document.xml: %w", err)
	}

	lines := strings.Count(text, "\n") + 1

	return &Result{
		Text:     text,
		FileType: "docx",
		Lines:    lines,
	}, nil
}

// extractTextFromDocxXML parses the WordML XML to extract plain text.
// Structure: <w:document> → <w:body> → <w:p> (paragraph) → <w:r> (run) → <w:t> (text)
func extractTextFromDocxXML(data []byte) (string, error) {
	decoder := xml.NewDecoder(bytes.NewReader(data))

	var buf strings.Builder
	inParagraph := false
	inRun := false
	inText := false
	var charData strings.Builder

	for {
		tok, err := decoder.Token()
		if err != nil {
			break // end of document
		}

		switch el := tok.(type) {
		case xml.StartElement:
			switch localName(el.Name) {
			case "p":
				if inParagraph {
					// Shouldn't happen in valid DOCX, but be safe.
					buf.WriteString("\n")
				}
				inParagraph = true
			case "r":
				inRun = true
			case "t":
				if inRun {
					inText = true
					charData.Reset()
				}
			case "br":
				// Line break inside a run.
				buf.WriteString("\n")
			}
		case xml.EndElement:
			switch localName(el.Name) {
			case "p":
				if inParagraph {
					buf.WriteString("\n")
					buf.WriteString("\n") // paragraph boundary
				}
				inParagraph = false
			case "r":
				inRun = false
			case "t":
				if inText {
					buf.WriteString(charData.String())
				}
				inText = false
			}
		case xml.CharData:
			if inText {
				charData.Write(el)
			}
		}
	}

	result := strings.TrimSpace(buf.String())
	// Collapse runs of more than 2 newlines.
	for strings.Contains(result, "\n\n\n") {
		result = strings.ReplaceAll(result, "\n\n\n", "\n\n")
	}
	return result, nil
}

// localName strips the namespace from an XML name.
func localName(name xml.Name) string {
	return name.Local
}
