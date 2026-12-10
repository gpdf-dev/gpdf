package layout

import (
	"reflect"
	"testing"

	"github.com/gpdf-dev/gpdf/document"
	"github.com/gpdf-dev/gpdf/internal/testshaper"
	"github.com/gpdf-dev/gpdf/internal/textshape"
	"github.com/gpdf-dev/gpdf/pdf/font"
)

// shapingResolver is the mock resolver (each character 0.5 em wide) with
// a fake text shaper.
type shapingResolver struct {
	mockFontResolver
	s font.Shaper
}

func (r *shapingResolver) TextShaper() font.Shaper { return r.s }

func shapingConstraints(width, height float64) Constraints {
	return Constraints{
		AvailableWidth:  width,
		AvailableHeight: height,
		FontResolver:    &shapingResolver{s: &testshaper.Shaper{}},
	}
}

func spanOf(t *testing.T, pn PlacedNode) *textshape.Span {
	t.Helper()
	s, ok := pn.Node.(*textshape.Span)
	if !ok {
		t.Fatalf("node is %T, want *textshape.Span", pn.Node)
	}
	return s
}

func TestLayoutText_ShapedLinesCarryParagraph(t *testing.T) {
	fl := &FlowLayout{}
	style := document.DefaultStyle()
	style.FontSize = 10
	// 5pt per character: "اب cd" fits in 25pt, then "ef تث".
	res := fl.LayoutText("اب cd ef تث", style, shapingConstraints(25, 100))
	if len(res.Children) != 2 {
		t.Fatalf("got %d lines, want 2", len(res.Children))
	}
	for i, want := range [][2]int{{0, 5}, {6, 11}} {
		s := spanOf(t, res.Children[i])
		if s.Start != want[0] || s.End != want[1] {
			t.Errorf("line %d range = [%d, %d), want %v", i, s.Start, s.End, want)
		}
		if string(s.Para) != "اب cd ef تث" || len(s.Levels) != len(s.Para) || s.ParaLevel != 1 {
			t.Errorf("line %d paragraph = %q, levels %v, level %d", i, string(s.Para), s.Levels, s.ParaLevel)
		}
		// The second line starts with Latin but stays right-to-left.
		if s.TextStyle.Direction != document.DirectionRTL {
			t.Errorf("line %d direction = %v, want RTL", i, s.TextStyle.Direction)
		}
	}
}

func TestLayoutText_ShapedOverflowKeepsDirection(t *testing.T) {
	fl := &FlowLayout{}
	style := document.DefaultStyle()
	style.FontSize = 10
	style.LineHeight = 1
	res := fl.LayoutText("اب cd ef gh", style, shapingConstraints(25, 10))
	over, ok := res.Overflow.(*document.Text)
	if !ok {
		t.Fatalf("overflow = %T", res.Overflow)
	}
	// The rest starts with Latin; it keeps the paragraph's direction
	// rather than detecting its own on the next page.
	if over.TextStyle.Direction != document.DirectionRTL {
		t.Errorf("overflow direction = %v, want RTL", over.TextStyle.Direction)
	}
}

func TestLayoutText_UnshapedUnchanged(t *testing.T) {
	fl := &FlowLayout{}
	style := document.DefaultStyle()
	style.Direction = document.DirectionRTL
	res := fl.LayoutText("ab", style, Constraints{AvailableWidth: 100, AvailableHeight: 100, FontResolver: &mockFontResolver{}})
	if _, ok := res.Children[0].Node.(*document.Text); !ok {
		t.Errorf("without a shaper, lines are plain text, got %T", res.Children[0].Node)
	}
}

func TestNewTextBidi_Paragraphs(t *testing.T) {
	c := shapingConstraints(100, 100)
	b := newTextBidi("ab\nاب\n", document.DirectionAuto, c)
	if b == nil {
		t.Fatal("newTextBidi = nil")
	}
	wantParas := []bidiPara{{0, 2, 0}, {3, 5, 1}, {6, 6, 0}}
	if !reflect.DeepEqual(b.paras, wantParas) {
		t.Errorf("paras = %v, want %v", b.paras, wantParas)
	}
	if want := []uint8{0, 0, 0, 1, 1, 1}; !reflect.DeepEqual(b.levels, want) {
		t.Errorf("levels = %v, want %v", b.levels, want)
	}
	// Several paragraphs may differ: the requested direction is kept.
	if d := b.direction(document.DirectionAuto); d != document.DirectionAuto {
		t.Errorf("direction = %v, want auto", d)
	}
	// A line spanning paragraphs is not a span of one.
	line := &document.Text{Content: "b\nا"}
	if got := b.span(line, 1, 4); got != document.DocumentNode(line) {
		t.Errorf("span across paragraphs = %T", got)
	}
	// An empty right-to-left paragraph is at level 1.
	if b := newTextBidi("\n", document.DirectionRTL, c); b.paras[0].level != 1 {
		t.Errorf("empty RTL paragraph level = %d", b.paras[0].level)
	}
	if newTextBidi("ab", document.DirectionAuto, Constraints{FontResolver: &mockFontResolver{}}) != nil {
		t.Error("no shaper: newTextBidi should be nil")
	}
	bad := Constraints{FontResolver: &shapingResolver{s: badLevels{&testshaper.Shaper{}}}}
	if newTextBidi("ab", document.DirectionAuto, bad) != nil || newRichBidi([]document.RichTextFragment{{Content: "ab"}}, 0, bad) != nil {
		t.Error("levels not matching the text should disable bidi")
	}
	if newRichBidi(nil, 0, c) != nil {
		t.Error("empty rich text has no levels")
	}
}

// badLevels returns the wrong number of levels.
type badLevels struct{ *testshaper.Shaper }

func (badLevels) BidiLevels([]rune, font.Direction) ([]uint8, uint8) { return []uint8{0}, 0 }

func TestLineRuneRanges(t *testing.T) {
	got := lineRuneRanges("اب cd\nef", []string{"اب", "cd", "ef"})
	if want := [][2]int{{0, 2}, {3, 5}, {6, 8}}; !reflect.DeepEqual(got, want) {
		t.Errorf("lineRuneRanges = %v, want %v", got, want)
	}
	if lineRuneRanges("abc", []string{"xyz"}) != nil {
		t.Error("unmatched lines should give nil")
	}
}

func TestSpacedChars(t *testing.T) {
	if n := spacedChars("ابcd", false); n != 4 {
		t.Errorf("unshaped = %d, want 4", n)
	}
	if n := spacedChars("ابcd", true); n != 2 {
		t.Errorf("shaped = %d, want 2: joining letters are not spaced", n)
	}
}

func TestLayoutRichText_VisualOrder(t *testing.T) {
	fl := &FlowLayout{}
	bold := document.DefaultStyle()
	bold.FontWeight = document.WeightBold
	rt := &document.RichText{
		Fragments: []document.RichTextFragment{
			{Content: "اب ", FragmentStyle: document.DefaultStyle()},
			{Content: "cd", FragmentStyle: bold},
		},
		BlockStyle: document.DefaultStyle(),
	}
	res := fl.LayoutRichText(rt, shapingConstraints(200, 100))
	if len(res.Children) != 1 {
		t.Fatalf("lines = %d", len(res.Children))
	}
	if d := res.Children[0].Node.Style().Direction; d != document.DirectionRTL {
		t.Errorf("line direction = %v, want resolved RTL", d)
	}
	runs := res.Children[0].Children
	if len(runs) != 2 {
		t.Fatalf("runs = %d", len(runs))
	}
	// Visual order: "cd" (level 2) on the left, then the space, then
	// the Arabic word. Each character is 6pt at the default 12pt.
	checkRun(t, runs[0], "cd", 0, 3, 5, document.DirectionLTR)
	checkRun(t, runs[1], "اب", 18, 0, 2, document.DirectionRTL)
	if s := spanOf(t, runs[0]); string(s.Para) != "اب cd" || s.ParaLevel != 1 {
		t.Errorf("paragraph = %q at level %d", string(s.Para), s.ParaLevel)
	}
}

func checkRun(t *testing.T, pn PlacedNode, text string, x float64, start, end int, dir document.TextDirection) {
	t.Helper()
	s := spanOf(t, pn)
	if s.Content != text || pn.Position.X != x || s.Start != start || s.End != end || s.TextStyle.Direction != dir {
		t.Errorf("run = %q at %v, [%d, %d), %v; want %q at %v, [%d, %d), %v",
			s.Content, pn.Position.X, s.Start, s.End, s.TextStyle.Direction, text, x, start, end, dir)
	}
}

func TestLayoutRichText_LevelChangeInWordDoesNotBreak(t *testing.T) {
	fl := &FlowLayout{}
	rt := &document.RichText{
		Fragments:  []document.RichTextFragment{{Content: "اب12", FragmentStyle: document.DefaultStyle()}},
		BlockStyle: document.DefaultStyle(),
	}
	// 12pt wide: room for the Arabic letters only, but the digits are
	// part of the same word.
	res := fl.LayoutRichText(rt, shapingConstraints(12, 100))
	if len(res.Children) != 1 {
		t.Fatalf("lines = %d, want 1", len(res.Children))
	}
	runs := res.Children[0].Children
	if len(runs) != 2 || spanOf(t, runs[0]).Content != "12" || spanOf(t, runs[1]).Content != "اب" {
		t.Errorf("runs = %v", runs)
	}
}

func TestVisualOrder_TrailingSpaces(t *testing.T) {
	b := &richBidi{level: 1}
	runs := []textRun{{text: "a", level: 2}, {text: " ", level: 0, isSpace: true}}
	// The trailing space takes the paragraph level (L1): it goes left of
	// the level-2 run in a right-to-left paragraph.
	if got := b.visualOrder(runs); !reflect.DeepEqual(got, []int{1, 0}) {
		t.Errorf("visualOrder = %v", got)
	}
}

func TestResolvePageNumbers_ShapedLine(t *testing.T) {
	style := document.DefaultStyle()
	style.Direction = document.DirectionRTL
	span := &textshape.Span{
		Text: document.Text{Content: "ص " + document.PageNumberPlaceholder, TextStyle: style},
		Para: []rune("x"), Levels: []uint8{1}, End: 1,
	}
	plain := &textshape.Span{Text: document.Text{Content: "ص"}, Para: []rune("ص"), Levels: []uint8{1}, End: 1}
	pages := []PageLayout{{Children: []PlacedNode{{Node: span}, {Node: plain}}}}
	ResolvePageNumbersWithFonts(pages, &shapingResolver{s: &testshaper.Shaper{}})

	got, ok := pages[0].Children[0].Node.(*document.Text)
	if !ok {
		t.Fatalf("resolved line is %T, want *document.Text", pages[0].Children[0].Node)
	}
	if got.Content != "ص 1" || got.TextStyle.Direction != document.DirectionRTL {
		t.Errorf("resolved = %q, %v", got.Content, got.TextStyle.Direction)
	}
	if pages[0].Children[1].Node != document.DocumentNode(plain) {
		t.Error("a line without placeholders must stay a span")
	}
}
