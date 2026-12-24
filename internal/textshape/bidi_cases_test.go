package textshape

import (
	"reflect"
	"testing"

	"github.com/gpdf-dev/gpdf/pdf/font"
)

// bidiCases are level resolution and reordering cases contributed by
// AhmedSafwat1 in issue #55, checked against go-text's bidi implementation.
// Levels are per rune after rule L1; visual lists the rune indices of each
// line from left to right after rule L2. gpdf takes the levels from the
// shaper, so only the reordering is tested here.
var bidiCases = []struct {
	name      string
	text      string
	dir       font.Direction
	paraLevel uint8
	levels    []uint8
	lines     [][2]int // rune ranges [start, end) of each line; nil = one line
	visual    [][]int  // per line, rune indices left to right
}{
	{
		name: "latin only",
		text: "abc", dir: font.DirectionLTR, paraLevel: 0,
		levels: []uint8{0, 0, 0},
		visual: [][]int{{0, 1, 2}},
	},
	{
		name: "arabic only, rtl",
		text: "ابت", dir: font.DirectionRTL, paraLevel: 1,
		levels: []uint8{1, 1, 1},
		visual: [][]int{{2, 1, 0}},
	},
	{
		name: "arabic only, auto",
		text: "ابت", dir: font.DirectionAuto, paraLevel: 1,
		levels: []uint8{1, 1, 1},
		visual: [][]int{{2, 1, 0}},
	},
	{
		// Same levels as with RTL: only paraLevel tells them apart.
		name: "arabic only, forced ltr",
		text: "ابت", dir: font.DirectionLTR, paraLevel: 0,
		levels: []uint8{1, 1, 1},
		visual: [][]int{{2, 1, 0}},
	},
	{
		// "AA 12 A": digits after AL become AN (W2), level 2.
		name: "number in arabic",
		text: "اب 12 ت", dir: font.DirectionRTL, paraLevel: 1,
		levels: []uint8{1, 1, 1, 2, 2, 1, 1},
		visual: [][]int{{6, 5, 3, 4, 2, 1, 0}},
	},
	{
		// "AA cd A"
		name: "latin in arabic",
		text: "اب cd ت", dir: font.DirectionRTL, paraLevel: 1,
		levels: []uint8{1, 1, 1, 2, 2, 1, 1},
		visual: [][]int{{6, 5, 3, 4, 2, 1, 0}},
	},
	{
		// "ab AA ef"
		name: "arabic in latin",
		text: "ab جد ef", dir: font.DirectionLTR, paraLevel: 0,
		levels: []uint8{0, 0, 0, 1, 1, 0, 0, 0},
		visual: [][]int{{0, 1, 2, 4, 3, 5, 6, 7}},
	},
	{
		// "ab AA 12 AA ef": the Arabic phrase is one RTL sequence, so its
		// last word comes first and the number stays in the middle.
		name: "arabic phrase with number in latin",
		text: "ab جد 12 هو ef", dir: font.DirectionLTR, paraLevel: 0,
		levels: []uint8{0, 0, 0, 1, 1, 1, 2, 2, 1, 1, 1, 0, 0, 0},
		visual: [][]int{{0, 1, 2, 10, 9, 8, 6, 7, 5, 4, 3, 11, 12, 13}},
	},
	{
		// "AA 1,250.00": separators between digits keep the number whole (W4).
		name: "amount with separators",
		text: "اب 1,250.00", dir: font.DirectionRTL, paraLevel: 1,
		levels: []uint8{1, 1, 1, 2, 2, 2, 2, 2, 2, 2, 2},
		visual: [][]int{{3, 4, 5, 6, 7, 8, 9, 10, 2, 1, 0}},
	},
	{
		// "AA 15%": after W2 the digits are AN, so % stays neutral (W5 does
		// not apply) and ends up on the left: shown as "%15", as browsers do.
		name: "percent in arabic",
		text: "اب 15%", dir: font.DirectionRTL, paraLevel: 1,
		levels: []uint8{1, 1, 1, 2, 2, 1},
		visual: [][]int{{5, 3, 4, 2, 1, 0}},
	},
	{
		// "AA (cd) A": brackets take the paragraph direction (N0). The
		// shaper mirrors them (L4); here only the order is checked.
		name: "brackets around latin in arabic",
		text: "اب (cd) ت", dir: font.DirectionRTL, paraLevel: 1,
		levels: []uint8{1, 1, 1, 1, 2, 2, 1, 1, 1},
		visual: [][]int{{8, 7, 6, 4, 5, 3, 2, 1, 0}},
	},
	{
		// "ab (AA) ef"
		name: "brackets around arabic in latin",
		text: "ab (جد) ef", dir: font.DirectionLTR, paraLevel: 0,
		levels: []uint8{0, 0, 0, 0, 1, 1, 0, 0, 0, 0},
		visual: [][]int{{0, 1, 2, 3, 5, 4, 6, 7, 8, 9}},
	},
	{
		// "12 AA cd": auto direction comes from the first letter, not the
		// digits.
		name: "auto skips leading digits",
		text: "12 اب cd", dir: font.DirectionAuto, paraLevel: 1,
		levels: []uint8{2, 2, 1, 1, 1, 1, 2, 2},
		visual: [][]int{{6, 7, 5, 4, 3, 2, 0, 1}},
	},
	{
		// "AA cd ef AA", wrapped after "cd" (the space at the break is
		// dropped). Levels come from the whole paragraph: line 2 starts with
		// Latin but stays in an RTL paragraph. This is the bug in #60, where
		// each line detected its own direction.
		name: "wrapped rtl paragraph",
		text: "اب cd ef تث", dir: font.DirectionAuto, paraLevel: 1,
		levels: []uint8{1, 1, 1, 2, 2, 2, 2, 2, 1, 1, 1},
		lines:  [][2]int{{0, 5}, {6, 11}},
		visual: [][]int{{3, 4, 2, 1, 0}, {10, 9, 8, 6, 7}},
	},
}

func TestReorder_BidiCases(t *testing.T) {
	for _, tc := range bidiCases {
		t.Run(tc.name, func(t *testing.T) {
			para := []rune(tc.text)
			if len(tc.levels) != len(para) {
				t.Fatalf("case has %d levels for %d runes", len(tc.levels), len(para))
			}
			lines := tc.lines
			if lines == nil {
				lines = [][2]int{{0, len(para)}}
			}
			for li, ln := range lines {
				levels := LineLevels(para, tc.levels, ln[0], ln[1], tc.paraLevel)
				var got []int
				for _, k := range Reorder(levels) {
					got = append(got, ln[0]+k)
				}
				if !reflect.DeepEqual(got, tc.visual[li]) {
					t.Errorf("line %d: visual = %v, want %v", li, got, tc.visual[li])
				}
			}
		})
	}
}
