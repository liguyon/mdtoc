package parse

import (
	"bytes"
	"errors"
	"strings"

	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/parser"
)

// Heading is a document-level Markdown heading with a 1-based absolute start line.
type Heading struct {
	Text  string
	Level int
	Start int
}

// Headings extracts document-level headings in source order from an LF-normalized
// body. fmLines is the number of front matter lines removed from the original input.
func Headings(body []byte, fmLines int) ([]Heading, error) {
	doc := parser.New().Parse(body)
	lines := indexLines(body)
	var headings []Heading
	for node := doc.FirstChild(); node != nil; node = node.NextSibling() {
		heading, ok := node.(*ast.Heading)
		if !ok {
			continue
		}
		segments := heading.Source()
		if len(segments) == 0 {
			return nil, errors.New("top-level heading has no source position")
		}

		parts := make([]string, 0, len(segments))
		for _, segment := range segments {
			parts = append(parts, string(bytes.TrimSpace(segment.Bytes(body))))
		}
		headings = append(headings, Heading{
			Text:  strings.Join(parts, " "),
			Level: heading.Level,
			Start: lines.lineOf(segments[0].Start) + fmLines,
		})
	}
	return headings, nil
}
