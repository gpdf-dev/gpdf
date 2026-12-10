package template

import (
	"bytes"
	"math"
	"reflect"
	"testing"

	"github.com/gpdf-dev/gpdf/document"
	"github.com/gpdf-dev/gpdf/internal/testfont"
	"github.com/gpdf-dev/gpdf/pdf/font"
)

// Test fonts: "Latin" (1000 units/em) has A and space; "JP" (2048
// units/em) has 日, 本 and its own A.
var (
	latinFont = testfont.Build(3, []uint16{0, 600, 250}, map[rune]uint16{'A': 1, ' ': 2})
	jpFont    = testfont.BuildUPEM(4, []uint16{0, 2048, 2048, 1024}, map[rune]uint16{'日': 1, '本': 2, 'A': 3}, 2048)
	jpBold    = testfont.BuildUPEM(3, []uint16{0, 1843, 1843}, map[rune]uint16{'日': 1, '本': 2}, 2048)
)

func parseFonts(t *testing.T, data map[string][]byte) map[string]*font.TrueTypeFont {
	t.Helper()
	fonts := make(map[string]*font.TrueTypeFont, len(data))
	for k, d := range data {
		ttf, err := font.ParseTrueType(d)
		if err != nil {
			t.Fatalf("ParseTrueType(%s): %v", k, err)
		}
		fonts[k] = ttf
	}
	return fonts
}

func almostEqual(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestFallback_MeasureString(t *testing.T) {
	fonts := parseFonts(t, map[string][]byte{"Latin": latinFont, "JP": jpFont})
	r := newBuiltinFontResolver(fonts)
	f := r.Resolve("Latin", document.WeightNormal, false)

	// Without fallback, 日 is missing from Latin and measured as its
	// .notdef glyph (0 wide in the test font).
	if got, want := r.MeasureString(f, "A日", 10), 6.0; !almostEqual(got, want) {
		t.Errorf("without fallback: MeasureString = %v, want %v", got, want)
	}

	r.fallbacks = []string{"JP"}
	// A comes from Latin (the primary has it), 日 from JP: 6 + 10.
	if got, want := r.MeasureString(f, "A日", 10), 16.0; !almostEqual(got, want) {
		t.Errorf("with fallback: MeasureString = %v, want %v", got, want)
	}
	// Characters no font has keep the primary's behavior (.notdef).
	if got, want := r.MeasureString(f, "é", 10), 0.0; !almostEqual(got, want) {
		t.Errorf("uncovered: MeasureString = %v, want %v", got, want)
	}
}

func TestFallback_StandardFontPrimary(t *testing.T) {
	fonts := parseFonts(t, map[string][]byte{"JP": jpFont})
	r := newBuiltinFontResolver(fonts)
	r.fallbacks = []string{"JP"}
	f := r.Resolve("", document.WeightNormal, false) // Helvetica

	// Helvetica A is 667/1000 em.
	if got, want := r.MeasureString(f, "A日本", 10), 6.67+20; !almostEqual(got, want) {
		t.Errorf("MeasureString = %v, want %v", got, want)
	}
}

func TestFallback_LineBreak(t *testing.T) {
	fonts := parseFonts(t, map[string][]byte{"Latin": latinFont, "JP": jpFont})
	r := newBuiltinFontResolver(fonts)
	r.fallbacks = []string{"JP"}
	f := r.Resolve("Latin", document.WeightNormal, false)

	// Each 日/本 is 10pt wide, so only two fit in 25pt.
	got := r.LineBreak(f, "日本日本", 10, 25)
	if want := []string{"日本", "日本"}; !reflect.DeepEqual(got, want) {
		t.Errorf("LineBreak = %q, want %q", got, want)
	}
}

func TestFallback_VariantAndCache(t *testing.T) {
	fonts := parseFonts(t, map[string][]byte{
		"Latin": latinFont, "Latin-Bold": latinFont, "JP": jpFont, "JP-Bold": jpBold,
	})
	r := newBuiltinFontResolver(fonts)
	r.fallbacks = []string{"JP"}

	bold := r.Resolve("Latin", document.WeightBold, false)
	if bold.ID != "Latin-Bold" {
		t.Fatalf("Resolve bold ID = %q", bold.ID)
	}
	// JP-Bold's 日 is 1843/2048 em.
	if got, want := r.MeasureString(bold, "日", 2048), 1843.0; !almostEqual(got, want) {
		t.Errorf("bold fallback width = %v, want %v (JP-Bold)", got, want)
	}
	italic := r.Resolve("Latin", document.WeightNormal, true) // Latin-Italic not registered
	if got, want := r.MeasureString(italic, "日", 2048), 2048.0; !almostEqual(got, want) {
		t.Errorf("italic fallback width = %v, want %v (base JP)", got, want)
	}

	first, second := r.fallbackFont("Latin-Bold"), r.fallbackFont("Latin-Bold")
	if first == nil || first != second {
		t.Error("fallback font should be cached per key")
	}
	if r.fallbackFont("Unknown") != nil {
		t.Error("an unknown primary font gets no fallback")
	}
}

func TestFallback_NoneApplies(t *testing.T) {
	fonts := parseFonts(t, map[string][]byte{"Latin": latinFont})
	r := newBuiltinFontResolver(fonts)
	r.fallbacks = []string{"NotRegistered"}
	if r.fallbackFont("Latin") != nil {
		t.Error("no registered fallback: expected nil")
	}
	f := r.Resolve("Latin", document.WeightNormal, false)
	if got := r.MeasureString(f, "A", 10); !almostEqual(got, 6) {
		t.Errorf("MeasureString = %v, want 6", got)
	}
}

// A space after a fallback character stays in the fallback font, as the
// renderer draws it, and is measured and wrapped with that font's width.
func TestFallback_SpaceKeepsFont(t *testing.T) {
	// "JPS" has 日, 本 and a half-em space; Latin's space is a quarter em.
	jps := testfont.BuildUPEM(4, []uint16{0, 2048, 2048, 1024}, map[rune]uint16{'日': 1, '本': 2, ' ': 3}, 2048)
	fonts := parseFonts(t, map[string][]byte{"Latin": latinFont, "JPS": jps})
	r := newBuiltinFontResolver(fonts)
	r.fallbacks = []string{"JPS"}
	f := r.Resolve("Latin", document.WeightNormal, false)

	if got, want := r.MeasureString(f, "日 本", 1000), 2500.0; !almostEqual(got, want) {
		t.Errorf("MeasureString = %v, want %v (JPS space)", got, want)
	}
	if got, want := r.MeasureString(f, "A 日", 1000), 1850.0; !almostEqual(got, want) {
		t.Errorf("MeasureString = %v, want %v (Latin space after A)", got, want)
	}
	// 2500 does not fit in 2400; with Latin's space (2250) it would.
	if got, want := r.LineBreak(f, "日 本", 1000, 2400), []string{"日", "本"}; !reflect.DeepEqual(got, want) {
		t.Errorf("LineBreak = %q, want %q", got, want)
	}
	if got := r.LineBreak(f, "", 1000, 2400); !reflect.DeepEqual(got, []string{""}) {
		t.Errorf("LineBreak(\"\") = %q", got)
	}
}

func TestWithFallbackFonts_Generate(t *testing.T) {
	doc := New(
		WithFont("Latin", latinFont),
		WithFont("JP", jpFont),
		WithFallbackFonts("JP"),
		WithDefaultFont("Latin", 12),
	)
	page := doc.AddPage()
	page.AutoRow(func(r *RowBuilder) {
		r.Col(12, func(c *ColBuilder) {
			c.Text("A 日本")
			c.Text("日本", Bold())
		})
	})
	data, err := doc.Generate()
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	for _, want := range []string{"/BaseFont /Latin", "/BaseFont /JP"} {
		if !bytes.Contains(data, []byte(want)) {
			t.Errorf("PDF missing %q: fallback font not embedded", want)
		}
	}

	// The option copies its arguments.
	families := []string{"JP"}
	var cfg Config
	WithFallbackFonts(families...)(&cfg)
	families[0] = "changed"
	if cfg.fallbackFonts[0] != "JP" {
		t.Error("WithFallbackFonts must copy the families")
	}
}

func TestWithFallbackFonts_Overlay(t *testing.T) {
	baseDoc := New()
	baseDoc.AddPage()
	base, err := baseDoc.Generate()
	if err != nil {
		t.Fatal(err)
	}
	existing, err := OpenExisting(base,
		WithFont("JP", jpFont),
		WithFallbackFonts("JP"),
	)
	if err != nil {
		t.Fatalf("OpenExisting: %v", err)
	}
	if err := existing.Overlay(0, func(p *PageBuilder) {
		p.AutoRow(func(r *RowBuilder) {
			r.Col(12, func(c *ColBuilder) { c.Text("Total 日本") })
		})
	}); err != nil {
		t.Fatalf("Overlay: %v", err)
	}
	out, err := existing.Save()
	if err != nil {
		t.Fatalf("Save: %v", err)
	}
	if !bytes.Contains(out, []byte("/BaseFont /JP")) {
		t.Error("overlay did not draw with the fallback font")
	}
}
