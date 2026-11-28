// Package source reads and normalizes Markdown input.
package source

import (
	"bytes"
	"io"
	"unicode/utf8"
)

// Doc holds Markdown input and its source metadata.
type Doc struct {
	Name     string    // Input name as supplied by the caller.
	Text     []byte    // Valid UTF-8 with LF line endings and the leading BOM removed.
	Warnings []Warning // Diagnostics from normalization.
	Lines    int       // Line count, excluding the empty segment after a final newline.
}

// Warning carries a stable code and the message shown to the user.
type Warning struct {
	Code    string
	Message string
}

// Read consumes r and normalizes its contents into a Doc.
// On a read error it returns a zero Doc and the original error.
func Read(name string, r io.Reader) (Doc, error) {
	text, err := io.ReadAll(r)
	if err != nil {
		return Doc{}, err
	}

	doc := Doc{Name: name}
	text = bytes.TrimPrefix(text, []byte("\uFEFF"))
	if !utf8.Valid(text) {
		text = bytes.ToValidUTF8(text, []byte("\uFFFD"))
		doc.Warnings = []Warning{{Code: "invalid_utf8_replaced", Message: "invalid UTF-8 replaced"}}
	}
	if bytes.IndexByte(text, '\r') >= 0 {
		text = bytes.ReplaceAll(text, []byte("\r\n"), []byte("\n"))
		text = bytes.ReplaceAll(text, []byte("\r"), []byte("\n"))
	}

	doc.Text = text
	doc.Lines = bytes.Count(text, []byte("\n"))
	if len(text) > 0 && text[len(text)-1] != '\n' {
		doc.Lines++
	}
	return doc, nil
}
