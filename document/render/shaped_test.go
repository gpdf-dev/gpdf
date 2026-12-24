package render

import (
	"errors"
	"strings"
	"testing"

	"github.com/gpdf-dev/gpdf/document"
	"github.com/gpdf-dev/gpdf/document/layout"
	"github.com/gpdf-dev/gpdf/internal/testshaper"
	"github.com/gpdf-dev/gpdf/internal/textshape"
	"github.com/gpdf-dev/gpdf/pdf/font"
)

// Shaping test fonts share glyph IDs, so that one fake shaper serves both:
// the "Arab" font has ا (1), ب (2) and space (3); "Latin" has space (3),
// c (6) and d (7). Advances match the fonts' widths.
var (
	shapeGIDs     = map[rune]uint16{'ا': 1, 'ب': 2, ' ': 3, 'c': 6, 'd': 7}
	shapeAdvances = map[uint16]int{1: 300, 2: 400, 3: 200, 6: 500, 7: 500}
)

func newShapingRenderer(t *testing.T) (*PDFRenderer, *testshaper.Shaper) {
	t.Helper()
	widths := []uint16{0, 300, 400, 200, 0, 0, 500, 500}
	arab := buildTestTTFData(8, widths, map[rune]uint16{'ا': 1, 'ب': 2, ' ': 3})
	latin := buildTestTTFData(8, widths, map[rune]uint16{' ': 3, 'c': 6, 'd': 7})
	r, _ := newTestRenderer(t)
	for name, data := range map[string][]byte{"Arab": arab, "Latin": latin} {
		ttf, err := font.ParseTrueType(data)
		if err != nil {
			t.Fatal(err)
		}
		r.RegisterTTFont(name, ttf, data)
	}
	s := &testshaper.Shaper{GIDs: shapeGIDs, Advances: shapeAdvances}
	r.SetShaper(s)
	r.SetFallbackFonts([]string{"Latin"})
	r.pageHeight = 100
	return r, s
}

// rtlSpan returns the line "اب cd" of a right-to-left paragraph.
func rtlSpan(style document.Style) *textshape.Span {
	para := []rune("اب cd")
	style.FontFamily = "Arab"
	style.FontSize = 10
	return &textshape.Span{
		Text:      document.Text{Content: string(para), TextStyle: style},
		Para:      para,
		Levels:    []uint8{1, 1, 1, 2, 2},
		ParaLevel: 1,
		Start:     0,
		End:       5,
	}
}

func renderLine(t *testing.T, r *PDFRenderer, node document.DocumentNode) string {
	t.Helper()
	r.pageContent = nil
	pn := layout.PlacedNode{Node: node, Size: document.Size{Width: 50, Height: 12}}
	style := node.Style()
	if err := r.renderNodeContent(pn, &style, document.Rectangle{X: 10, Y: 20, Width: 50, Height: 12}, 0); err != nil {
		t.Fatalf("renderNodeContent: %v", err)
	}
	return string(r.pageContent)
}

func TestRenderShaped_VisualOrder(t *testing.T) {
	r, s := newShapingRenderer(t)
	got := renderLine(t, r, rtlSpan(document.DefaultStyle()))

	// "cd" (level 2) is drawn first, on the left, in the Latin fallback;
	// then the Arabic piece, whose glyphs the shaper returned reversed.
	latinRes, arabRes := r.fontMap["Latin"], r.fontMap["Arab"]
	want := "/Span <</ActualText <" + utf16BEHex("اب cd") + ">>> BDC\n" +
		"0 g\n" +
		"BT\n/" + latinRes + " 10 Tf\n10 70 Td\n[<0006><0007>] TJ\nET\n" +
		"BT\n/" + arabRes + " 10 Tf\n20 70 Td\n[<0003><0002><0001>] TJ\nET\n" +
		"EMC\n"
	if got != want {
		t.Errorf("content =\n%s\nwant\n%s", got, want)
	}

	runs := s.Runs()
	if len(runs) != 2 {
		t.Fatalf("shaped %d runs, want 2", len(runs))
	}
	if runs[0].Face.Key != "Arab" || runs[0].Start != 0 || runs[0].End != 3 || runs[0].Direction != font.DirectionRTL {
		t.Errorf("first run = %+v", runs[0])
	}
	if runs[1].Face.Key != "Latin" || runs[1].Start != 3 || runs[1].End != 5 || runs[1].Direction != font.DirectionLTR {
		t.Errorf("second run = %+v", runs[1])
	}
	if string(runs[1].Paragraph) != "اب cd" {
		t.Errorf("run paragraph = %q, want the whole paragraph", string(runs[1].Paragraph))
	}
}

func TestRenderShaped_Spacing(t *testing.T) {
	r, _ := newShapingRenderer(t)
	style := document.DefaultStyle()
	style.LetterSpacing = 1
	style.WordSpacing = 2
	got := renderLine(t, r, rtlSpan(style))

	// Latin is letter-spaced after each glyph (1pt = 100 units at 10pt);
	// the Arabic piece is not, but its space gets the word spacing. The
	// Arabic piece starts after "cd" and its letter spacing: 10+10+2.
	for _, want := range []string{
		"[<0006> -100 <0007> -100 ] TJ\n",
		"22 70 Td\n[<0003> -200 <0002><0001>] TJ\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("content missing %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, " Tc\n") || strings.Contains(got, " Tw\n") {
		t.Errorf("shaped glyphs must not use Tc or Tw:\n%s", got)
	}
}

func TestRenderShaped_TextNodeResolvesLevels(t *testing.T) {
	r, s := newShapingRenderer(t)
	style := document.DefaultStyle()
	style.FontFamily = "Arab"
	style.Direction = document.DirectionRTL
	got := renderLine(t, r, &document.Text{Content: "اب", TextStyle: style})
	if !strings.Contains(got, "[<0002><0001>] TJ") {
		t.Errorf("content =\n%s", got)
	}
	if runs := s.Runs(); len(runs) != 1 || runs[0].Direction != font.DirectionRTL {
		t.Errorf("runs = %+v", runs)
	}
}

func TestRenderShaped_StandardFontReversed(t *testing.T) {
	r, s := newShapingRenderer(t)
	style := document.DefaultStyle()
	style.Direction = document.DirectionRTL
	style.LetterSpacing = 1
	got := renderLine(t, r, &document.Text{Content: "!?", TextStyle: style})

	// Neutrals in a right-to-left paragraph: drawn reversed, in Helvetica,
	// with Tc since the font is not shaped.
	for _, want := range []string{"1 Tc\n(?!) Tj\n0 Tc\n", "/ActualText"} {
		if !strings.Contains(got, want) {
			t.Errorf("content missing %q:\n%s", want, got)
		}
	}
	if len(s.Runs()) != 0 {
		t.Error("a standard font must not be shaped")
	}

	// Left-to-right text in a standard font is not marked.
	got = renderLine(t, r, &document.Text{Content: "ok", TextStyle: document.DefaultStyle()})
	if strings.Contains(got, "/ActualText") || !strings.Contains(got, "(ok) Tj") {
		t.Errorf("content =\n%s", got)
	}
}

func TestRenderShaped_SimulatedStyles(t *testing.T) {
	r, _ := newShapingRenderer(t)
	style := document.DefaultStyle()
	style.FontWeight = document.WeightBold
	style.FontStyle = document.StyleItalic
	got := renderLine(t, r, rtlSpan(style))
	// Neither font has a bold or italic face: both simulate them.
	if n := strings.Count(got, "2 Tr\n"); n != 2 {
		t.Errorf("simulated bold %d times, want 2:\n%s", n, got)
	}
	if !strings.Contains(got, "1 0 0.2126 1 10 70 Tm\n") || strings.Contains(got, " Td\n") {
		t.Errorf("italic must position with Tm:\n%s", got)
	}
}

func TestRenderShaped_Error(t *testing.T) {
	r, s := newShapingRenderer(t)
	s.Fail = "Latin"
	style := rtlSpan(document.DefaultStyle()).TextStyle
	pn := layout.PlacedNode{Node: rtlSpan(document.DefaultStyle())}
	err := r.renderNodeContent(pn, &style, document.Rectangle{}, 0)
	if !errors.Is(err, testshaper.ErrShape) || !strings.Contains(err.Error(), `"Latin"`) {
		t.Errorf("err = %v, want the shaper's error with the font key", err)
	}
}

func TestRenderShaped_Unshapeable(t *testing.T) {
	r, s := newShapingRenderer(t)
	style := document.DefaultStyle()
	style.FontFamily = "Unknown"
	// A font gpdf has no metrics for, and a span that does not match its
	// paragraph, are drawn as without a shaper.
	got := renderLine(t, r, &document.Text{Content: "ab", TextStyle: style})
	if !strings.Contains(got, "(ab) Tj") {
		t.Errorf("content =\n%s", got)
	}
	bad := rtlSpan(document.DefaultStyle())
	bad.End = 9
	got = renderLine(t, r, bad)
	if strings.Contains(got, "/ActualText") {
		t.Errorf("invalid span should be drawn as text:\n%s", got)
	}
	if len(s.Runs()) != 0 {
		t.Errorf("runs = %+v", s.Runs())
	}
	if _, _, _, _, ok := shapeInput(s, &document.Text{}); ok {
		t.Error("empty text has nothing to shape")
	}
	if _, _, _, _, ok := shapeInput(s, &document.Image{}); ok {
		t.Error("an image has nothing to shape")
	}
	if _, ok := textOf(&document.Image{}); ok {
		t.Error("textOf(image)")
	}
}

func TestOverlayRenderShaped(t *testing.T) {
	pr, s := newShapingRenderer(t)
	r := NewOverlayRenderer(200, 100, pr.ttFonts, pr.ttFontData)
	r.SetShaper(s)
	r.SetFallbackFonts([]string{"Latin"})
	res, err := r.RenderOverlay([]layout.PlacedNode{{Node: rtlSpan(document.DefaultStyle()), Size: document.Size{Width: 50, Height: 12}}})
	if err != nil {
		t.Fatal(err)
	}
	got := string(res.Content)
	for _, want := range []string{"/ActualText", "[<0006><0007>] TJ", "[<0003><0002><0001>] TJ"} {
		if !strings.Contains(got, want) {
			t.Errorf("overlay content missing %q:\n%s", want, got)
		}
	}

	s.Fail = "Arab"
	if _, err := r.RenderOverlay([]layout.PlacedNode{{Node: rtlSpan(document.DefaultStyle())}}); !errors.Is(err, testshaper.ErrShape) {
		t.Errorf("overlay err = %v", err)
	}
}
