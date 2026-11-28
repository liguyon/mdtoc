package render

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"io"
	"strings"

	"github.com/liguyon/mdtoc/internal/outline"
)

// JSONOptions supplies document metadata and the heading level limit.
type JSONOptions struct {
	FilePath         *string // Original input path, or nil for stdin.
	WarningCodes     []string
	LineCount        int
	FrontMatterLines int
	MaxLevel         int // Zero shows all heading levels.
}

type jsonDocument struct {
	Preamble         *jsonRange    `json:"preamble"`
	Source           jsonSource    `json:"source"`
	Headings         []jsonHeading `json:"headings"`
	Warnings         []string      `json:"warnings"`
	SchemaVersion    int           `json:"schema_version"`
	LineCount        int           `json:"line_count"`
	FrontMatterLines int           `json:"front_matter_lines"`
	TotalHeadings    int           `json:"total_headings"`
}

type jsonSource struct {
	Path *string `json:"path"`
	Kind string  `json:"kind"`
}

type jsonRange struct {
	StartLine int `json:"start_line"`
	EndLine   int `json:"end_line"`
}

type jsonHeading struct {
	ParentStartLine *int   `json:"parent_start_line"`
	Title           string `json:"title"`
	Level           int    `json:"level"`
	StartLine       int    `json:"start_line"`
	EndLine         int    `json:"end_line"`
}

// JSON writes one compact JSON document followed by a newline.
func JSON(w io.Writer, o outline.Outline, opt JSONOptions) error {
	doc := jsonDocument{
		SchemaVersion:    1,
		Source:           jsonSource{Kind: "stdin"},
		LineCount:        opt.LineCount,
		FrontMatterLines: opt.FrontMatterLines,
		Headings:         []jsonHeading{},
		Warnings:         append([]string{}, opt.WarningCodes...),
	}
	if opt.FilePath != nil {
		path := strings.ToValidUTF8(*opt.FilePath, "\uFFFD")
		doc.Source = jsonSource{Kind: "file", Path: &path}
	}

	preambleStart, preambleEnd := opt.FrontMatterLines+1, opt.LineCount
	if len(o.Roots) > 0 {
		preambleEnd = o.Roots[0].Start - 1
	}
	if preambleStart <= preambleEnd {
		doc.Preamble = &jsonRange{StartLine: preambleStart, EndLine: preambleEnd}
	}

	doc.collectHeadings(o.Roots, nil, opt.MaxLevel)
	encoded, err := json.Marshal(&doc, jsontext.EscapeForHTML(true), jsontext.EscapeForJS(true))
	if err != nil {
		return err
	}
	_, err = w.Write(append(encoded, '\n'))
	return err
}

func (doc *jsonDocument) collectHeadings(nodes []*outline.Node, parentStart *int, maxLevel int) {
	for _, node := range nodes {
		doc.TotalHeadings++
		if maxLevel == 0 || node.Level <= maxLevel {
			doc.Headings = append(doc.Headings, jsonHeading{
				Title: node.Title, Level: node.Level, StartLine: node.Start, EndLine: node.End,
				ParentStartLine: parentStart,
			})
		}
		doc.collectHeadings(node.Children, &node.Start, maxLevel)
	}
}
