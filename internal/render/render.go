// Package render writes Markdown outlines as trees or JSON.
package render

import (
	"bufio"
	"io"
	"strconv"
	"strings"

	"github.com/rivo/uniseg"

	"github.com/liguyon/mdtoc/internal/outline"
)

const (
	prefixWidth = 4
	rangeGap    = 6
)

// Options controls the root label, heading level limit, connectors, and dot leaders.
type Options struct {
	Root     string
	MaxLevel int // Zero shows all heading levels.
	ASCII    bool
	Dots     bool
}

type connectors struct {
	branch, last, continuation string
}

type row struct {
	label      string
	lineRange  string
	labelWidth int
}

type visibleTree struct {
	connectors connectors
	rows       []row
	maxLevel   int
	maxLabel   int
	maxRange   int
}

// Render writes the visible headings and their inclusive line ranges to w.
func Render(w io.Writer, o outline.Outline, opt Options) error {
	tree := visibleTree{
		connectors: connectors{branch: "├── ", last: "└── ", continuation: "│   "},
		maxLevel:   opt.MaxLevel,
	}
	if opt.ASCII {
		tree.connectors = connectors{branch: "|-- ", last: "`-- ", continuation: "|   "}
	}
	tree.flatten(o.Roots, "", 1)

	out := bufio.NewWriter(w)
	if _, err := out.WriteString(opt.Root + "\n"); err != nil {
		return err
	}
	for _, row := range tree.rows {
		gap := tree.maxLabel - row.labelWidth + rangeGap + tree.maxRange - len(row.lineRange)
		var padding string
		if opt.Dots {
			padding = " " + strings.Repeat(".", gap-2) + " "
		} else {
			padding = strings.Repeat(" ", gap)
		}
		if _, err := out.WriteString(row.label + padding + row.lineRange + "\n"); err != nil {
			return err
		}
	}
	return out.Flush()
}

func (t *visibleTree) flatten(nodes []*outline.Node, prefix string, depth int) {
	last := len(nodes) - 1
	for last >= 0 && !t.visible(nodes[last]) {
		last--
	}

	for i, node := range nodes[:last+1] {
		if !t.visible(node) {
			continue
		}
		branch, continuation := t.connectors.branch, t.connectors.continuation
		if i == last {
			branch, continuation = t.connectors.last, "    "
		}
		lineRange := strconv.Itoa(node.Start) + "-" + strconv.Itoa(node.End)
		labelWidth := prefixWidth*depth + uniseg.StringWidth(node.Title)
		t.rows = append(t.rows, row{
			label:      prefix + branch + node.Title,
			labelWidth: labelWidth,
			lineRange:  lineRange,
		})
		t.maxLabel = max(t.maxLabel, labelWidth)
		t.maxRange = max(t.maxRange, len(lineRange))
		t.flatten(node.Children, prefix+continuation, depth+1)
	}
}

func (t *visibleTree) visible(node *outline.Node) bool {
	return t.maxLevel == 0 || node.Level <= t.maxLevel
}
