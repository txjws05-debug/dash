package parser

import (
	"archive/zip"
	"bytes"
	"testing"
)

func TestDocxParser(t *testing.T) {
	// Create a minimal DOCX file (ZIP containing word/document.xml).
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)

	// Minimal WordML document.
	docXML := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
  <w:body>
    <w:p>
      <w:r>
        <w:t>Hello World</w:t>
      </w:r>
    </w:p>
    <w:p>
      <w:r>
        <w:t>This is a test document.</w:t>
      </w:r>
    </w:p>
    <w:p>
      <w:r>
        <w:t>项目: Alpha</w:t>
      </w:r>
    </w:p>
    <w:p>
      <w:r>
        <w:t>语言: Go</w:t>
      </w:r>
    </w:p>
  </w:body>
</w:document>`

	docFile, err := w.Create("word/document.xml")
	if err != nil {
		t.Fatal(err)
	}
	docFile.Write([]byte(docXML))

	// Add dummy [Content_Types].xml and _rels/.rels (required for valid DOCX).
	contentTypes := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
  <Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
  <Default Extension="xml" ContentType="application/xml"/>
  <Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>
</Types>`
	ctFile, _ := w.Create("[Content_Types].xml")
	ctFile.Write([]byte(contentTypes))

	relsFile, _ := w.Create("_rels/.rels")
	relsFile.Write([]byte(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/>
</Relationships>`))

	w.Close()

	// Parse it.
	parser := &DocxParser{}
	result, err := parser.Parse(buf.Bytes())
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if result.FileType != "docx" {
		t.Errorf("expected filetype docx, got %s", result.FileType)
	}

	if !bytes.Contains([]byte(result.Text), []byte("Hello World")) {
		t.Errorf("expected 'Hello World' in text, got: %s", result.Text)
	}

	if !bytes.Contains([]byte(result.Text), []byte("Go")) {
		t.Errorf("expected 'Go' in text, got: %s", result.Text)
	}

	t.Logf("Extracted text (%d lines):\n%s", result.Lines, result.Text)
}

func TestPDFParser(t *testing.T) {
	// PDF parsers need a real PDF file; test that registration works.
	p, ok := Registry["pdf"]
	if !ok {
		t.Fatal("PDF parser not registered")
	}
	if p == nil {
		t.Fatal("PDF parser is nil")
	}
}

func TestDocxRegistration(t *testing.T) {
	p, ok := Registry["docx"]
	if !ok {
		t.Fatal("DOCX parser not registered")
	}
	if p == nil {
		t.Fatal("DOCX parser is nil")
	}
}

func TestParserDispatchText(t *testing.T) {
	tests := []struct {
		ext      string
		fileType string
	}{
		{"md", "markdown"},
		{"txt", "text"},
	}

	for _, tt := range tests {
		t.Run(tt.ext, func(t *testing.T) {
			result, err := ParseFile([]byte("test content"), tt.ext)
			if err != nil {
				t.Fatalf("ParseFile(%s) failed: %v", tt.ext, err)
			}
			if result.FileType != tt.fileType {
				t.Errorf("expected FileType=%s, got %s", tt.fileType, result.FileType)
			}
		})
	}

	// Unknown extension should fall back to text parser.
	result, err := ParseFile([]byte("test"), "xyz")
	if err != nil {
		t.Fatalf("ParseFile(xyz) fallback failed: %v", err)
	}
	if result.FileType != "text" {
		t.Errorf("unknown extension fallback: expected text, got %s", result.FileType)
	}
}
