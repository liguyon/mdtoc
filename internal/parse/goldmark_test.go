package parse_test

import (
	"slices"
	"testing"

	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/parser"
)

func TestGoldmarkHeadingSource(t *testing.T) {
	t.Parallel()

	src := []byte("é preface\n\n  ## ATX ###\n\nFirst title\nSecond title\n---\n\n#\n## ##\n")
	headings := documentHeadings(parser.New().Parse(src))
	type segment struct {
		text  string
		start int
	}
	want := []struct {
		segments []segment
		level    int
		kind     ast.HeadingKind
	}{
		{[]segment{{"ATX", 17}}, 2, ast.HeadingKindATX},
		{[]segment{{"First title\n", 26}, {"Second title", 38}}, 2, ast.HeadingKindSetext},
		{nil, 1, ast.HeadingKindATX},
		{nil, 2, ast.HeadingKindATX},
	}
	if len(headings) != len(want) {
		t.Fatalf("got %d headings, want %d", len(headings), len(want))
	}
	for i, h := range headings {
		expected := want[i]
		if h.HeadingKind != expected.kind || h.Level != expected.level {
			t.Errorf("heading %d is %v level %d, want %v level %d", i, h.HeadingKind, h.Level, expected.kind, expected.level)
		}
		got := make([]segment, 0, len(h.Source()))
		for _, source := range h.Source() {
			got = append(got, segment{string(source.Bytes(src)), source.Start})
		}
		if !slices.Equal(got, expected.segments) {
			t.Errorf("heading %d segments = %+v, want %+v", i, got, expected.segments)
		}
	}
}

func TestGoldmarkHeadingText(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name, markdown, want string
	}{
		{"default decoder", `# \* &amp; &#65; &#x42;`, "* & A B"},
		{"literal attribute", "# Title {#id}", "Title {#id}"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			src := []byte(tt.markdown)
			h := singleHeading(t, src)
			if got := headingText(t, h, src); got != tt.want {
				t.Errorf("heading text = %q, want %q", got, tt.want)
			}
			if _, ok := h.Attribute("id"); ok {
				t.Error("heading has an id attribute")
			}
		})
	}
}

func TestGoldmarkDocumentTraversal(t *testing.T) {
	t.Parallel()

	src := []byte("# First\n\n> # Quote\n\n- # List\n\n<div>\n# HTML\n</div>\n\n~~~\n# Fence\n~~~\n\nLast\n----\n")
	doc := parser.New().Parse(src)
	headings := documentHeadings(doc)
	titles := make([]string, 0, len(headings))
	for _, h := range headings {
		titles = append(titles, headingText(t, h, src))
	}
	if want := []string{"First", "Last"}; !slices.Equal(titles, want) {
		t.Errorf("document heading titles = %q, want %q", titles, want)
	}

	var nested []string
	err := ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if h, ok := node.(*ast.Heading); entering && ok && h.Parent() != doc {
			nested = append(nested, headingText(t, h, src))
		}
		return ast.WalkContinue, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"Quote", "List"}; !slices.Equal(nested, want) {
		t.Errorf("nested heading titles = %q, want %q", nested, want)
	}
}

func TestGoldmarkCodeSpanValue(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name, markdown, want string
	}{
		{"literal text and space trimming", "# `  &amp; \\*  `", ` &amp; \* `},
		{"multiline normalization", "` one\ntwo `\n===", "one two"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			src := []byte(tt.markdown)
			child := singleHeading(t, src).FirstChild()
			code, ok := child.(*ast.CodeSpan)
			if !ok {
				t.Fatalf("first child is %T, want *ast.CodeSpan", child)
			}
			if got := code.Value.Value(src); got != tt.want {
				t.Errorf("code span value = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGoldmarkAutoLinkLabel(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name, label string
	}{
		{"URL", "https://example.org/?q=&amp;"},
		{"email", "a@example.org"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			src := []byte("# <" + tt.label + ">")
			child := singleHeading(t, src).FirstChild()
			link, ok := child.(*ast.AutoLink)
			if !ok {
				t.Fatalf("first child is %T, want *ast.AutoLink", child)
			}
			if got := link.Label.Value(src); got != tt.label {
				t.Errorf("autolink label = %q, want %q", got, tt.label)
			}
		})
	}
}

func documentHeadings(doc ast.Node) []*ast.Heading {
	var headings []*ast.Heading
	for node := doc.FirstChild(); node != nil; node = node.NextSibling() {
		if h, ok := node.(*ast.Heading); ok {
			headings = append(headings, h)
		}
	}
	return headings
}

func singleHeading(t *testing.T, src []byte) *ast.Heading {
	t.Helper()

	headings := documentHeadings(parser.New().Parse(src))
	if len(headings) != 1 {
		t.Fatalf("got %d headings, want 1", len(headings))
	}
	return headings[0]
}

func headingText(t *testing.T, h *ast.Heading, src []byte) string {
	t.Helper()

	child := h.FirstChild()
	node, ok := child.(*ast.Text)
	if !ok {
		t.Fatalf("first child is %T, want *ast.Text", child)
	}
	if next := node.NextSibling(); next != nil {
		t.Fatalf("unexpected second child %T", next)
	}
	return node.Value.Value(src)
}
