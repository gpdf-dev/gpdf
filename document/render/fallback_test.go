package render

import (
	"reflect"
	"strings"
	"testing"

	"github.com/gpdf-dev/gpdf/document"
	"github.com/gpdf-dev/gpdf/document/layout"
	"github.com/gpdf-dev/gpdf/internal/testfont"
	"github.com/gpdf-dev/gpdf/pdf/font"
)

// fallbackTestFonts returns "Latin" (A, space; 1000 units/em), "JP" (日, 本;
// 2048 units/em) and "JP-Bold".
func fallbackTestFonts(t *testing.T) (map[string]*font.TrueTypeFont, map[string][]byte) {
	t.Helper()
	data := map[string][]byte{
		"Latin":   testfont.Build(3, []uint16{0, 600, 250}, map[rune]uint16{'A': 1, ' ': 2}),
		"JP":      testfont.BuildUPEM(3, []uint16{0, 2048, 2048}, map[rune]uint16{'日': 1, '本': 2}, 2048),
		"JP-Bold": testfont.BuildUPEM(3, []uint16{0, 2048, 2048}, map[rune]uint16{'日': 1, '本': 2}, 2048),
	}
	fonts := make(map[string]*font.TrueTypeFont, len(data))
	for k, d := range data {
		ttf, err := font.ParseTrueType(d)
		if err != nil {
			t.Fatalf("ParseTrueType(%s): %v", k, err)
		}
		fonts[k] = ttf
	}
	return fonts, data
}

func TestSplitFallbackRuns(t *testing.T) {
	fonts, _ := fallbackTestFonts(t)
	style := document.DefaultStyle()

	got := splitFallbackRuns("A日 A", "Latin", []string{"JP"}, fonts, 10, style)
	want := []textRun{
		{key: "Latin", text: "A", x: 0},
		{key: "JP", text: "日", x: 6},
		{key: "Latin", text: " A", x: 16},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("runs = %+v, want %+v", got, want)
	}

	for name, runs := range map[string][]textRun{
		"all in primary":       splitFallbackRuns("A A", "Latin", []string{"JP"}, fonts, 10, style),
		"no fallback present":  splitFallbackRuns("A日", "Latin", []string{"Missing"}, fonts, 10, style),
		"unknown primary font": splitFallbackRuns("A日", "Unknown", []string{"JP"}, fonts, 10, style),
	} {
		if runs != nil {
			t.Errorf("%s: runs = %+v, want nil", name, runs)
		}
	}
}

func TestSplitFallbackRuns_StandardPrimaryAndSpacing(t *testing.T) {
	fonts, _ := fallbackTestFonts(t)
	style := document.DefaultStyle()
	style.LetterSpacing = 1
	style.WordSpacing = 2

	// Helvetica "A " is 667 + 278 units; Tc adds 1 per character and Tw 2
	// per space, as the standard font is written with one-byte codes.
	got := splitFallbackRuns("A 日本A", "Helvetica", []string{"JP"}, fonts, 10, style)
	if len(got) != 3 {
		t.Fatalf("runs = %+v, want 3", got)
	}
	if want := 6.67 + 2.78 + 2*1 + 2; !almostEqualFloat(got[1].x, want) {
		t.Errorf("JP run x = %v, want %v", got[1].x, want)
	}
	// Tw does not apply to the two-byte codes of a TrueType font.
	if want := got[1].x + 20 + 2*1; !almostEqualFloat(got[2].x, want) {
		t.Errorf("last run x = %v, want %v", got[2].x, want)
	}
}

func almostEqualFloat(a, b float64) bool {
	d := a - b
	return d < 1e-9 && d > -1e-9
}

func TestFallbackSimulation(t *testing.T) {
	style := document.DefaultStyle()
	style.FontWeight = document.WeightBold
	style.FontStyle = document.StyleItalic
	for key, want := range map[string][2]bool{
		"JP":            {true, true},
		"JP-Bold":       {false, true},
		"JP-Italic":     {true, false},
		"JP-BoldItalic": {false, false},
	} {
		b, i := fallbackSimulation(key, style)
		if [2]bool{b, i} != want {
			t.Errorf("fallbackSimulation(%q) = (%v, %v), want %v", key, b, i, want)
		}
	}
	b, i := fallbackSimulation("JP", document.DefaultStyle())
	if b || i {
		t.Error("regular style needs no simulation")
	}
}

func TestPDFRenderer_RenderTextWithFallback(t *testing.T) {
	fonts, data := fallbackTestFonts(t)
	r, _ := newTestRenderer(t)
	for k, f := range fonts {
		r.RegisterTTFont(k, f, data[k])
	}
	r.pageHeight = 800

	style := document.DefaultStyle()
	style.FontFamily = "Latin"
	style.FontSize = 10

	// Without fallbacks the line is drawn in one font, as before.
	if err := r.RenderText("A日", document.Point{X: 10, Y: 10}, style); err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(r.pageContent), "BT\n"); n != 1 {
		t.Fatalf("without fallback: %d text objects, want 1", n)
	}

	r.pageContent = nil
	r.SetFallbackFonts([]string{"JP"})
	if err := r.RenderText("A日", document.Point{X: 10, Y: 10}, style); err != nil {
		t.Fatal(err)
	}
	got := string(r.pageContent)
	if n := strings.Count(got, "BT\n"); n != 2 {
		t.Fatalf("with fallback: %d text objects, want 2:\n%s", n, got)
	}
	for _, want := range []string{"10 780 Td\n<0001> Tj", "16 780 Td\n<0001> Tj"} {
		if !strings.Contains(got, want) {
			t.Errorf("content missing %q:\n%s", want, got)
		}
	}
	if r.fontMap["Latin"] == r.fontMap["JP"] || r.fontMap["JP"] == "" {
		t.Errorf("fonts not registered separately: %v", r.fontMap)
	}
}

func TestPDFRenderer_RenderTextWithFallback_Bold(t *testing.T) {
	fonts, data := fallbackTestFonts(t)
	r, _ := newTestRenderer(t)
	for k, f := range fonts {
		r.RegisterTTFont(k, f, data[k])
	}
	r.pageHeight = 800
	r.SetFallbackFonts([]string{"JP"})
	style := document.DefaultStyle()
	style.FontFamily = "Latin"
	style.FontSize = 10

	// Latin has no bold face, so bold text simulates bold in Latin and
	// uses JP with simulated bold too, as layout measured it.
	r.pageContent = nil
	style.FontWeight = document.WeightBold
	if err := r.RenderText("日", document.Point{X: 10, Y: 10}, style); err != nil {
		t.Fatal(err)
	}
	if _, ok := r.fontMap["JP-Bold"]; ok {
		t.Error("JP-Bold used although the primary font has no bold face")
	}
	if !strings.Contains(string(r.pageContent), "2 Tr") {
		t.Errorf("JP run should simulate bold:\n%s", r.pageContent)
	}

	// With a bold Latin face, bold text uses JP-Bold without simulation.
	r.RegisterTTFont("Latin-Bold", fonts["Latin"], data["Latin"])
	r.pageContent = nil
	if err := r.RenderText("日", document.Point{X: 10, Y: 10}, style); err != nil {
		t.Fatal(err)
	}
	if r.fontMap["JP-Bold"] == "" {
		t.Error("bold text should use JP-Bold")
	}
	if strings.Contains(string(r.pageContent), "2 Tr") {
		t.Errorf("JP-Bold run should not simulate bold:\n%s", r.pageContent)
	}
}

func TestPDFRenderer_SetFallbackFontsCopies(t *testing.T) {
	r, _ := newTestRenderer(t)
	families := []string{"JP"}
	r.SetFallbackFonts(families)
	families[0] = "changed"
	if r.fallbacks[0] != "JP" {
		t.Error("SetFallbackFonts must copy the families")
	}
}

// fallbackResolver is a FontResolver with fixed metrics that reports
// fallback fonts, as the template package's resolver does.
type fallbackResolver struct {
	families []string
}

func (fallbackResolver) Resolve(family string, _ document.FontWeight, _ bool) layout.ResolvedFont {
	return layout.ResolvedFont{ID: family, Metrics: layout.FontMetrics{Ascender: 0.8, Descender: -0.2, LineHeight: 1.2, CapHeight: 0.7}}
}

func (fallbackResolver) MeasureString(_ layout.ResolvedFont, text string, size float64) float64 {
	return float64(len([]rune(text))) * size
}

func (fallbackResolver) LineBreak(_ layout.ResolvedFont, text string, _, _ float64) []string {
	return []string{text}
}

func (f fallbackResolver) FallbackFonts() []string { return f.families }

func TestOverlayRenderer_RenderTextWithFallback(t *testing.T) {
	fonts, data := fallbackTestFonts(t)
	o := NewOverlayRenderer(600, 800, fonts, data)
	style := document.DefaultStyle()
	style.FontFamily = "Latin"
	style.FontSize = 10

	o.SetFallbackFonts([]string{"JP"})
	o.renderText("A日", document.Point{X: 10, Y: 10}, style)
	got := string(o.content)
	if n := strings.Count(got, "BT\n"); n != 2 {
		t.Fatalf("%d text objects, want 2:\n%s", n, got)
	}
	if !strings.Contains(got, "16 780 Td\n<0001> Tj") {
		t.Errorf("JP run not placed after the Latin run:\n%s", got)
	}
	if _, ok := o.fontObjects["JP"]; !ok {
		t.Error("JP font object not registered")
	}

	// RenderOverlayContent takes the fallbacks from the font resolver.
	text := &document.Text{Content: "A日", TextStyle: style}
	res, err := RenderOverlayContent([]document.DocumentNode{text}, document.Size{Width: 600, Height: 800},
		document.UniformEdges(document.Pt(0)), fonts, data,
		fallbackResolver{families: []string{"JP"}})
	if err != nil {
		t.Fatalf("RenderOverlayContent: %v", err)
	}
	if n := strings.Count(string(res.Content), "BT\n"); n != 2 {
		t.Errorf("RenderOverlayContent: %d text objects, want 2:\n%s", n, res.Content)
	}
}
