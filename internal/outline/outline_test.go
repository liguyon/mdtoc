package outline_test

import (
	"testing"

	"github.com/liguyon/mdtoc/internal/outline"
	"github.com/liguyon/mdtoc/internal/parse"
)

func TestBuild(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		headings []parse.Heading
		want     []*outline.Node
		lastLine int
	}{
		{
			name: "hierarchy and inclusive ranges",
			headings: []parse.Heading{
				{Level: 3, Text: "Overview", Start: 3},
				{Level: 1, Text: "Guide", Start: 5},
				{Level: 3, Text: "Setup", Start: 7},
				{Level: 5, Text: "Prerequisites", Start: 8},
				{Level: 2, Text: "Install", Start: 10},
				{Level: 2, Text: "Configure", Start: 11},
				{Level: 4, Text: "Defaults", Start: 12},
				{Level: 1, Text: "Usage", Start: 15},
				{Level: 6, Text: "Examples", Start: 17},
			},
			lastLine: 20,
			want: []*outline.Node{
				{Level: 3, Title: "Overview", Start: 3, End: 4},
				{Level: 1, Title: "Guide", Start: 5, End: 14, Children: []*outline.Node{
					{Level: 3, Title: "Setup", Start: 7, End: 9, Children: []*outline.Node{
						{Level: 5, Title: "Prerequisites", Start: 8, End: 9},
					}},
					{Level: 2, Title: "Install", Start: 10, End: 10},
					{Level: 2, Title: "Configure", Start: 11, End: 14, Children: []*outline.Node{
						{Level: 4, Title: "Defaults", Start: 12, End: 14},
					}},
				}},
				{Level: 1, Title: "Usage", Start: 15, End: 20, Children: []*outline.Node{
					{Level: 6, Title: "Examples", Start: 17, End: 20},
				}},
			},
		},
		{name: "empty file"},
		{name: "content without headings", lastLine: 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := outline.Build(tt.headings, tt.lastLine)
			assertNodes(t, "document", got.Roots, tt.want)
		})
	}
}

func assertNodes(t *testing.T, parent string, got, want []*outline.Node) {
	t.Helper()

	if len(got) != len(want) {
		t.Fatalf("%q has %d children, want %d", parent, len(got), len(want))
	}
	for i, wantNode := range want {
		gotNode := got[i]
		if gotNode == nil {
			t.Fatalf("%q child %d is nil, want %q", parent, i, wantNode.Title)
		}
		if gotNode.Title != wantNode.Title || gotNode.Level != wantNode.Level ||
			gotNode.Start != wantNode.Start || gotNode.End != wantNode.End {
			t.Errorf("%q child %d = %q H%d %d-%d, want %q H%d %d-%d", parent, i,
				gotNode.Title, gotNode.Level, gotNode.Start, gotNode.End,
				wantNode.Title, wantNode.Level, wantNode.Start, wantNode.End)
		}
		assertNodes(t, wantNode.Title, gotNode.Children, wantNode.Children)
	}
}
