package djot_parser

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTableBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name string
		doc  string
		want []DjotNode
	}{
		{"paragraph between tables", "| two | columns |\n\nxyz\n\n| one | two | three |", []DjotNode{TableNode, ParagraphNode, TableNode}},
		{"blank line", "| a |\n\n| b |", []DjotNode{TableNode, TableNode}},
		{"blank line with spaces", "| a |\n   \n| b |", []DjotNode{TableNode, TableNode}},
		{"caption", "| a |\n\n^ Caption\n\nAfter", []DjotNode{TableNode, ParagraphNode}},
		{"list before table", "- item\n\n| a |\n\nAfter", []DjotNode{UnorderedListNode, TableNode, ParagraphNode}},
		{"next section", "# First\n\n| a |\n\n# Second", []DjotNode{SectionNode, SectionNode}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			blocks := BuildDjotAst([]byte(tc.doc))[0].Children
			var got []DjotNode
			for _, block := range blocks {
				got = append(got, block.Type)
			}
			require.Equal(t, tc.want, got)
		})
	}
}

func TestContiguousTableRows(t *testing.T) {
	blocks := BuildDjotAst([]byte("| a |\n| b | c |"))[0].Children
	require.Len(t, blocks, 1)
	require.Equal(t, TableNode, blocks[0].Type)
	rows := blocks[0].Children
	require.Len(t, rows, 2)
	require.Len(t, rows[0].Children, 1)
	require.Len(t, rows[1].Children, 2)
}
