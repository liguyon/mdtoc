package render_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/liguyon/mdtoc/internal/outline"
	"github.com/liguyon/mdtoc/internal/render"
)

func TestRenderTree(t *testing.T) {
	t.Parallel()

	const root = "a-very-long-directory-name/guide.md"
	tree := outline.Outline{Roots: []*outline.Node{
		{Level: 1, Title: "Guide", Start: 4, End: 24, Children: []*outline.Node{
			{Level: 3, Title: "Jump", Start: 8, End: 11, Children: []*outline.Node{
				{Level: 4, Title: "Leaf", Start: 9, End: 11},
			}},
			{Level: 2, Title: "Install", Start: 12, End: 24, Children: []*outline.Node{
				{Level: 3, Title: "Note", Start: 24, End: 24},
			}},
		}},
		{Level: 1, Title: "Usage", Start: 25, End: 30},
	}}

	t.Run("UTF-8", func(t *testing.T) {
		t.Parallel()
		assertRender(t, tree, render.Options{Root: root}, root+`
├── Guide              4-24
│   ├── Jump           8-11
│   │   └── Leaf       9-11
│   └── Install       12-24
│       └── Note      24-24
└── Usage             25-30
`)
	})
	t.Run("ASCII", func(t *testing.T) {
		t.Parallel()
		assertRender(t, tree, render.Options{Root: root, ASCII: true}, root+"\n"+
			"|-- Guide              4-24\n"+
			"|   |-- Jump           8-11\n"+
			"|   |   `-- Leaf       9-11\n"+
			"|   `-- Install       12-24\n"+
			"|       `-- Note      24-24\n"+
			"`-- Usage             25-30\n")
	})
}

func TestRenderDepth(t *testing.T) {
	t.Parallel()

	const root = "guide.md"
	// Explicit siblings exercise a visible child followed by a hidden child.
	tree := outline.Outline{Roots: []*outline.Node{
		{Level: 1, Title: "Guide", Start: 1, End: 99, Children: []*outline.Node{
			{Level: 2, Title: "Setup", Start: 10, End: 19},
			{Level: 3, Title: "Hidden", Start: 20, End: 99, Children: []*outline.Node{
				{Level: 4, Title: "Very long", Start: 21, End: 99},
			}},
		}},
		{Level: 5, Title: "Tail", Start: 100, End: 10000},
	}}

	assertRender(t, tree, render.Options{Root: root}, root+`
├── Guide                       1-99
│   ├── Setup                  10-19
│   └── Hidden                 20-99
│       └── Very long          21-99
└── Tail                   100-10000
`)
	assertRender(t, tree, render.Options{Root: root, MaxLevel: 2}, root+`
└── Guide           1-99
    └── Setup      10-19
`)
}

func TestRenderDisplayWidth(t *testing.T) {
	t.Parallel()

	const root = "width.md"
	tree := outline.Outline{Roots: []*outline.Node{
		{Level: 1, Title: "漢字", Start: 1, End: 1},
		{Level: 1, Title: "e\u0301abc", Start: 2, End: 2},
		{Level: 1, Title: "👩‍💻ab", Start: 3, End: 3},
		{Level: 1, Title: "abc·", Start: 4, End: 4},
	}}

	t.Run("UTF-8", func(t *testing.T) {
		t.Parallel()
		assertRender(t, tree, render.Options{Root: root}, root+"\n"+
			"├── 漢字      1-1\n"+
			"├── e\u0301abc      2-2\n"+
			"├── 👩‍💻ab      3-3\n"+
			"└── abc·      4-4\n")
	})
	t.Run("ASCII", func(t *testing.T) {
		t.Parallel()
		assertRender(t, tree, render.Options{Root: root, ASCII: true}, root+"\n"+
			"|-- 漢字      1-1\n"+
			"|-- e\u0301abc      2-2\n"+
			"|-- 👩‍💻ab      3-3\n"+
			"`-- abc·      4-4\n")
	})
}

func TestRenderRootOnly(t *testing.T) {
	t.Parallel()

	const root = "<stdin>"
	assertRender(t, outline.Outline{}, render.Options{Root: root}, root+"\n")

	tree := outline.Outline{Roots: []*outline.Node{
		{Level: 3, Title: "Hidden", Start: 1, End: 1},
	}}
	assertRender(t, tree, render.Options{Root: root, MaxLevel: 2}, root+"\n")
}

func TestRenderWriterError(t *testing.T) {
	t.Parallel()

	writeErr := errors.New("output failed")
	tests := []struct {
		name  string
		title string
	}{
		{name: "short output", title: "Heading"},
		{name: "long output", title: strings.Repeat("a", 8192)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			tree := outline.Outline{Roots: []*outline.Node{
				{Level: 1, Title: tt.title, Start: 1, End: 1},
			}}
			err := render.Render(failingWriter{err: writeErr}, tree, render.Options{Root: "guide.md"})
			if !errors.Is(err, writeErr) {
				t.Errorf("Render() error = %v, want %v", err, writeErr)
			}
		})
	}
}

type failingWriter struct{ err error }

func (w failingWriter) Write([]byte) (int, error) {
	return 0, w.err
}

func assertRender(t *testing.T, tree outline.Outline, opt render.Options, want string) {
	t.Helper()
	var got strings.Builder
	if err := render.Render(&got, tree, opt); err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if output := got.String(); output != want {
		t.Errorf("Render() output = %q\nwant: %q", output, want)
	}
}
