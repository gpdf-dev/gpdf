package template

import (
	"bytes"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/gpdf-dev/gpdf/document"
	"github.com/gpdf-dev/gpdf/document/layout"
	"github.com/gpdf-dev/gpdf/internal/testfont"
	"github.com/gpdf-dev/gpdf/internal/testshaper"
	"github.com/gpdf-dev/gpdf/internal/textshape"
	"github.com/gpdf-dev/gpdf/pdf/font"
)

// arabFont has ا (1), ب (2), space (3) and a ligature glyph (4), at 1000
// units/em. The fake shaper replaces "اب" with the ligature, which is
// narrower than the two letters.
var arabFont = testfont.Build(5, []uint16{0, 300, 400, 200, 500}, map[rune]uint16{'ا': 1, 'ب': 2, ' ': 3})

func newArabShaper() *testshaper.Shaper {
	return &testshaper.Shaper{
		GIDs:      map[rune]uint16{'ا': 1, 'ب': 2, ' ': 3},
		Advances:  map[uint16]int{1: 300, 2: 400, 3: 200, 4: 500},
		Ligatures: map[string]uint16{"اب": 4},
	}
}

func shapingResolver(t *testing.T, s font.Shaper) (*builtinFontResolver, layout.ResolvedFont) {
	t.Helper()
	r := newBuiltinFontResolver(parseFonts(t, map[string][]byte{"Arab": arabFont, "Latin": latinFont}))
	r.shaper = s
	return r, r.Resolve("Arab", document.WeightNormal, false)
}

func TestShaper_MeasureString(t *testing.T) {
	s := newArabShaper()
	r, lf := shapingResolver(t, s)

	// "ابا": the ligature (500) and ا (300), instead of 300+400+300.
	if got, want := r.MeasureString(lf, "ابا", 10), 8.0; !almostEqual(got, want) {
		t.Errorf("MeasureString = %v, want %v", got, want)
	}
	n := len(s.Runs())
	r.MeasureString(lf, "ابا", 20)
	if len(s.Runs()) != n {
		t.Error("measuring the same text again should use the cache")
	}
	if got := r.TextShaper(); got != s {
		t.Error("TextShaper should return the shaper")
	}

	// Line breaking uses the shaped widths: "اب اب" is 5+2+5 = 12pt at
	// 10pt, which fits in 12pt (unshaped it would be 16pt).
	if got := r.LineBreak(lf, "اب اب", 10, 12); !reflect.DeepEqual(got, []string{"اب اب"}) {
		t.Errorf("LineBreak = %q", got)
	}
}

func TestShaper_MeasureFallsBack(t *testing.T) {
	// A standard font alone has nothing to shape; an unknown font has no
	// metrics; a failing shaper leaves the text measured unshaped.
	s := newArabShaper()
	r, lf := shapingResolver(t, s)
	helv := r.Resolve("", document.WeightNormal, false)
	if got, want := r.MeasureString(helv, "A", 10), 6.67; !almostEqual(got, want) {
		t.Errorf("Helvetica = %v, want %v", got, want)
	}
	if r.shapeFaces("Unknown") != nil || r.shapeFaces(helv.ID) != nil {
		t.Error("shapeFaces should be nil without a TrueType face")
	}
	if len(s.Runs()) != 0 {
		t.Errorf("runs = %v", s.Runs())
	}
	if got := r.MeasureString(lf, "", 10); got != 0 {
		t.Errorf("empty = %v", got)
	}

	s.Fail = "Arab"
	if got, want := r.MeasureString(lf, "اب", 10), 7.0; !almostEqual(got, want) {
		t.Errorf("failing shaper: MeasureString = %v, want unshaped %v", got, want)
	}

	// Bidi levels that do not match the text are not used.
	r.shaper = badLevelsShaper{s}
	r.shapeCache = shapeCache{}
	if got, want := r.MeasureString(lf, "اب", 10), 7.0; !almostEqual(got, want) {
		t.Errorf("bad levels: MeasureString = %v, want unshaped %v", got, want)
	}
}

type badLevelsShaper struct{ *testshaper.Shaper }

func (badLevelsShaper) BidiLevels([]rune, font.Direction) ([]uint8, uint8) { return nil, 0 }

func TestShaper_FallbackFaces(t *testing.T) {
	s := newArabShaper()
	r, _ := shapingResolver(t, s)
	r.fallbacks = []string{"Arab"}
	f := r.Resolve("Latin", document.WeightNormal, false)
	// A is shaped in Latin (the fake shaper gives it 500 units), the
	// ligature in the Arabic fallback (500).
	if got, want := r.MeasureString(f, "Aاب", 10), 10.0; !almostEqual(got, want) {
		t.Errorf("MeasureString = %v, want %v", got, want)
	}
	runs := s.Runs()
	if len(runs) != 2 || runs[0].Face.Key != "Latin" || runs[1].Face.Key != "Arab" {
		t.Errorf("runs = %+v", runs)
	}
}

func TestWithShaper_Generate(t *testing.T) {
	s := newArabShaper()
	doc := New(
		WithFont("Arab", arabFont),
		WithDefaultFont("Arab", 12),
		WithShaper(s),
	)
	doc.AddPage().AutoRow(func(r *RowBuilder) {
		r.Col(12, func(c *ColBuilder) {
			c.Text("اب ا", RTL(), AlignRight())
			c.RichText(func(rt *RichTextBuilder) {
				rt.Span("ا")
				rt.Span("ب", Bold())
			}, Direction(document.DirectionRTL))
		})
	})
	data, err := doc.Generate()
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if !bytes.Contains(data, []byte("/BaseFont /Arab")) {
		t.Error("font not embedded")
	}

	var drawn []font.ShapeRun
	for _, run := range s.Runs() {
		if run.Face.Key == "Arab" && len(run.Face.Data) > 0 {
			drawn = append(drawn, run)
		}
	}
	// Both paragraphs are shaped right to left. The bold letter of the
	// RichText is shaped with the whole paragraph as context.
	var sawContext bool
	for _, run := range drawn {
		if run.Direction != font.DirectionRTL {
			t.Errorf("run %+v is not right-to-left", run)
		}
		if string(run.Paragraph) == "اب" && run.Start == 1 && run.End == 2 {
			sawContext = true
		}
	}
	if !sawContext {
		t.Errorf("RichText fragment not shaped in its paragraph: %+v", drawn)
	}
}

func TestWithShaper_GenerateError(t *testing.T) {
	s := newArabShaper()
	s.Fail = "Arab"
	doc := New(WithFont("Arab", arabFont), WithDefaultFont("Arab", 12), WithShaper(s))
	doc.AddPage().AutoRow(func(r *RowBuilder) {
		r.Col(12, func(c *ColBuilder) { c.Text("اب") })
	})
	_, err := doc.Generate()
	if !errors.Is(err, testshaper.ErrShape) || !strings.Contains(err.Error(), `"Arab"`) {
		t.Errorf("Generate err = %v, want the shaper's error with the font key", err)
	}
}

func TestDirection_NoEffectWithoutShaper(t *testing.T) {
	gen := func(opts ...TextOption) []byte {
		doc := New(WithFont("Arab", arabFont), WithDefaultFont("Arab", 12))
		doc.AddPage().AutoRow(func(r *RowBuilder) {
			r.Col(12, func(c *ColBuilder) { c.Text("اب ا", opts...) })
		})
		data, err := doc.Generate()
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	if !bytes.Equal(gen(), gen(RTL())) {
		t.Error("RTL() without a shaper must not change the output")
	}
}

func TestDirectionOptions(t *testing.T) {
	var st document.Style
	RTL()(&st)
	if st.Direction != document.DirectionRTL || st.TextAlign != document.AlignLeft {
		t.Errorf("RTL() = direction %v, align %v; it must not change alignment", st.Direction, st.TextAlign)
	}
	Direction(document.DirectionLTR)(&st)
	if st.Direction != document.DirectionLTR {
		t.Error("Direction(LTR)")
	}
	var cfg Config
	s := newArabShaper()
	WithShaper(s)(&cfg)
	if cfg.shaper != s {
		t.Error("WithShaper")
	}
}

func TestParseDirection(t *testing.T) {
	for in, want := range map[string]document.TextDirection{"rtl": document.DirectionRTL, "LTR": document.DirectionLTR, "auto": document.DirectionAuto} {
		if got, ok := parseDirection(in); !ok || got != want {
			t.Errorf("parseDirection(%q) = %v, %v", in, got, ok)
		}
	}
	for _, in := range []string{"", "up"} {
		if _, ok := parseDirection(in); ok {
			t.Errorf("parseDirection(%q) should not be ok", in)
		}
	}
}

func TestFromJSON_Direction(t *testing.T) {
	s := newArabShaper()
	schema := []byte(`{
	  "page": { "size": "A4", "margins": "20mm" },
	  "body": [
	    { "row": { "cols": [
	      { "span": 12, "text": "اب", "style": { "direction": "rtl", "align": "right", "fontFamily": "Arab" } }
	    ]}}
	  ]
	}`)
	doc, err := FromJSON(schema, nil, WithFont("Arab", arabFont), WithShaper(s))
	if err != nil {
		t.Fatalf("FromJSON: %v", err)
	}
	if _, err := doc.Generate(); err != nil {
		t.Fatalf("Generate: %v", err)
	}
	found := false
	for _, run := range s.Runs() {
		if run.Direction == font.DirectionRTL && len(run.Face.Data) > 0 {
			found = true
		}
	}
	if !found {
		t.Errorf("JSON direction not applied: runs %+v", s.Runs())
	}
}

func TestWithShaper_Overlay(t *testing.T) {
	baseDoc := New()
	baseDoc.AddPage()
	base, err := baseDoc.Generate()
	if err != nil {
		t.Fatal(err)
	}
	s := newArabShaper()
	existing, err := OpenExisting(base, WithFont("Arab", arabFont), WithShaper(s))
	if err != nil {
		t.Fatalf("OpenExisting: %v", err)
	}
	if err := existing.Overlay(0, func(p *PageBuilder) {
		p.AutoRow(func(r *RowBuilder) {
			r.Col(12, func(c *ColBuilder) { c.Text("اب", FontFamily("Arab"), RTL()) })
		})
	}); err != nil {
		t.Fatalf("Overlay: %v", err)
	}
	if len(s.Runs()) == 0 {
		t.Error("overlay text was not shaped")
	}

	s.Fail = "Arab"
	err = existing.Overlay(0, func(p *PageBuilder) {
		p.AutoRow(func(r *RowBuilder) {
			r.Col(12, func(c *ColBuilder) { c.Text("ب", FontFamily("Arab")) })
		})
	})
	if !errors.Is(err, testshaper.ErrShape) {
		t.Errorf("overlay err = %v", err)
	}
}

var _ textshape.Provider = (*builtinFontResolver)(nil)
