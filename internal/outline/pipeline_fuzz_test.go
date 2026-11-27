package outline_test

import (
	"bytes"
	"testing"

	"github.com/liguyon/mdtoc/internal/outline"
	"github.com/liguyon/mdtoc/internal/parse"
	"github.com/liguyon/mdtoc/internal/source"
)

func FuzzParseOutline(f *testing.F) {
	for _, seed := range []string{
		"",
		"\ufeff---\r\ntitle: Demo\r\n---\r\nFirst line\r\nSecond line\r\n===========\r\n",
		"#\n##\n###",
		"# Outside\n```sh\n# Inside a fence\n```\n",
		"# invalid \xff title\n",
	} {
		f.Add([]byte(seed))
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		doc, err := source.Read("<fuzz>", bytes.NewReader(input))
		if err != nil {
			t.Fatal(err)
		}
		body, fmLines := parse.SplitFrontmatter(doc.Text)
		headings, err := parse.Headings(body, fmLines)
		if err != nil {
			t.Fatal(err)
		}

		checkParsedHeadings(t, headings, doc.Lines)
		tree := outline.Build(headings, doc.Lines)
		remaining := checkOutlineNodes(t, tree.Roots, nil, headings, doc.Lines)
		if len(remaining) != 0 {
			t.Fatalf("outline is missing %d of %d parsed headings", len(remaining), len(headings))
		}
	})
}

func checkParsedHeadings(t *testing.T, headings []parse.Heading, lastLine int) {
	t.Helper()
	previousStart := 0
	for _, heading := range headings {
		if heading.Level < 1 || heading.Level > 6 {
			t.Fatalf("heading level outside 1–6: %+v", heading)
		}
		if heading.Start <= previousStart || heading.Start > lastLine {
			t.Fatalf("heading start %d must follow %d and be within %d lines", heading.Start, previousStart, lastLine)
		}
		previousStart = heading.Start
	}
}

// checkOutlineNodes matches nodes in preorder and returns the unmatched headings.
func checkOutlineNodes(t *testing.T, nodes []*outline.Node, parent *outline.Node, headings []parse.Heading, lastLine int) []parse.Heading {
	t.Helper()
	previousEnd := 0
	for _, node := range nodes {
		if len(headings) == 0 {
			t.Fatalf("extra outline node: %+v", node)
		}
		heading := headings[0]
		if node.Title != heading.Text || node.Level != heading.Level || node.Start != heading.Start {
			t.Fatalf("outline node = %+v, want heading %+v", node, heading)
		}
		if node.Start < 1 || node.Start > node.End || node.End > lastLine {
			t.Fatalf("node %q has invalid range %d-%d in %d lines", node.Title, node.Start, node.End, lastLine)
		}
		if parent != nil && (node.Start < parent.Start || node.End > parent.End) {
			t.Fatalf("child range %d-%d falls outside parent range %d-%d", node.Start, node.End, parent.Start, parent.End)
		}
		if node.Start <= previousEnd {
			t.Fatalf("node range %d-%d must follow sibling ending at %d", node.Start, node.End, previousEnd)
		}
		previousEnd = node.End
		headings = checkOutlineNodes(t, node.Children, node, headings[1:], lastLine)
	}
	return headings
}
