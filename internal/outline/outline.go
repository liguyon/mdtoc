// Package outline builds a hierarchy of Markdown headings and their sections.
package outline

import "github.com/liguyon/mdtoc/internal/parse"

// Outline contains the top-level sections in source order.
type Outline struct {
	Roots []*Node
}

// Node is a heading and its section, with inclusive 1-based line bounds.
type Node struct {
	Title    string
	Children []*Node
	Level    int
	Start    int
	End      int
}

// Build arranges headings from parse.Headings into sections that end before
// the next heading of equal or higher rank or on the document's last line.
func Build(headings []parse.Heading, lastLine int) Outline {
	root := Node{}
	stack := []*Node{&root}

	for _, heading := range headings {
		for top := stack[len(stack)-1]; top.Level >= heading.Level; top = stack[len(stack)-1] {
			top.End = heading.Start - 1
			stack = stack[:len(stack)-1]
		}

		node := &Node{Level: heading.Level, Title: heading.Text, Start: heading.Start}
		parent := stack[len(stack)-1]
		parent.Children = append(parent.Children, node)
		stack = append(stack, node)
	}

	for _, node := range stack[1:] {
		node.End = lastLine
	}

	return Outline{Roots: root.Children}
}
