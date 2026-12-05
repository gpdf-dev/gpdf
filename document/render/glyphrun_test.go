package render

import (
	"bytes"
	"compress/zlib"
	"io"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/gpdf-dev/gpdf/document"
	"github.com/gpdf-dev/gpdf/internal/fontglyph"
	"github.com/gpdf-dev/gpdf/pdf"
	"github.com/gpdf-dev/gpdf/pdf/font"
)

// buildGlyphTestFont returns a font with unitsPerEm 1000 where glyph 5 has
// no rune, like a ligature or a contextual form.
func buildGlyphTestFont(t *testing.T) (*font.TrueTypeFont, []byte) {
	t.Helper()
	runeMap := map[rune]uint16{'A': 1, 'B': 2, 'C': 3, ' ': 4}
	widths := []uint16{0, 600, 700, 500, 250, 900}
	data := buildTestTTFData(6, widths, runeMap)
	ttf, err := font.ParseTrueType(data)
	if err != nil {
		t.Fatalf("ParseTrueType: %v", err)
	}
	return ttf, data
}

func TestWriteGlyphs(t *testing.T) {
	ttf, _ := buildGlyphTestFont(t)
	var buf strings.Builder
	writeGlyphs(&buf, ttf, 1000, []fontglyph.Glyph{
		{ID: 1, Text: "A", XAdvance: 600},                            // advance matches /W: no adjustment
		{ID: 2, Text: "B", XAdvance: 650},                            // 50 narrower than /W
		{ID: 3, Text: "C", XOffset: -100, YOffset: 200, XAdvance: 0}, // mark
		{ID: 5, Text: "fi", XAdvance: 900},
	}, 10)

	want := "[<0001><0002> 50 ] TJ\n" +
		"2 Ts\n[100 <0003> 400] TJ\n0 Ts\n" +
		"[<0005>] TJ\n"
	if got := buf.String(); got != want {
		t.Errorf("writeGlyphs =\n%q\nwant\n%q", got, want)
	}

	used := fontglyph.Used(ttf)
	if !reflect.DeepEqual(used, map[uint16]string{1: "A", 2: "B", 3: "C", 5: "fi"}) {
		t.Errorf("recorded glyphs = %v", used)
	}
	if len(ttf.UsedRunes()) != 0 {
		t.Error("drawing by glyph ID must not record runes")
	}
}

func TestWriteGlyphs_MarkWithoutYOffsetAndBadUPEM(t *testing.T) {
	ttf, _ := buildGlyphTestFont(t)
	var buf strings.Builder
	writeGlyphs(&buf, ttf, 1000, []fontglyph.Glyph{{ID: 3, XOffset: 50, XAdvance: 500}}, 10)
	if got, want := buf.String(), "[-50 <0003> 50] TJ\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}

	buf.Reset()
	writeGlyphs(&buf, ttf, 0, []fontglyph.Glyph{{ID: 1}}, 10)
	if buf.Len() != 0 {
		t.Errorf("unitsPerEm 0 should write nothing, got %q", buf.String())
	}
}

func TestRenderGlyphRuns(t *testing.T) {
	ttf, data := buildGlyphTestFont(t)
	r, _ := newTestRenderer(t)
	r.RegisterTTFont("Test", ttf, data)

	style := document.DefaultStyle()
	runs := []glyphRun{
		{family: "Test", glyphs: []fontglyph.Glyph{{ID: 5, Text: "AB", XAdvance: 900}}},
		{family: "Missing", glyphs: []fontglyph.Glyph{{ID: 1, Text: "x", XAdvance: 600}}},
		{family: "Test"},
		{family: "Test", glyphs: []fontglyph.Glyph{{ID: 3, Text: "C", XAdvance: 500}}},
	}
	if err := r.renderGlyphRuns("ABC", runs, 10, 20, 12, style, false, false); err != nil {
		t.Fatalf("renderGlyphRuns: %v", err)
	}
	got := string(r.pageContent)
	for _, want := range []string{
		"/Span <</ActualText <FEFF004100420043>>> BDC\n",
		"BT\n10 20 Td\n",
		"<0005>",
		"<0003>",
		"ET\nEMC\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("content missing %q:\n%s", want, got)
		}
	}
	if n := strings.Count(got, " Tf\n"); n != 1 {
		t.Errorf("font set %d times, want once for consecutive runs of one font:\n%s", n, got)
	}
}

func TestRenderGlyphRuns_SimulatedStyles(t *testing.T) {
	ttf, data := buildGlyphTestFont(t)
	r, _ := newTestRenderer(t)
	r.RegisterTTFont("Test", ttf, data)

	style := document.DefaultStyle()
	style.LetterSpacing = 1
	runs := []glyphRun{{family: "Test", glyphs: []fontglyph.Glyph{{ID: 1, Text: "A", XAdvance: 600}}}}
	if err := r.renderGlyphRuns("A", runs, 10, 20, 12, style, true, true); err != nil {
		t.Fatalf("renderGlyphRuns: %v", err)
	}
	got := string(r.pageContent)
	for _, want := range []string{"2 Tr\n", "1 0 0.2126 1 10 20 Tm\n", "1 Tc\n", "0 Tc\n", "0 Tr\n"} {
		if !strings.Contains(got, want) {
			t.Errorf("content missing %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, " Td\n") {
		t.Error("italic should position with Tm, not Td")
	}
}

func TestUTF16BEHex(t *testing.T) {
	for in, want := range map[string]string{
		"":              "FEFF",
		"A":             "FEFF0041",
		"\u0644\u0627":  "FEFF06440627",
		"\U0001F600":    "FEFFD83DDE00",
		"日本":            "FEFF65E5672C",
		"(paren)\\back": "FEFF00280070006100720065006E0029005C006200610063006B",
	} {
		if got := utf16BEHex(in); got != want {
			t.Errorf("utf16BEHex(%q) = %s, want %s", in, got, want)
		}
	}
}

func TestToUnicodeText(t *testing.T) {
	got := toUnicodeText(
		map[rune]uint16{'A': 1, ' ': 4, '\u00A0': 4},
		map[uint16]string{1: "shaped A", 5: "fi", 6: ""},
	)
	want := map[uint16]string{1: "A", 4: " ", 5: "fi", 6: ""}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("toUnicodeText = %v, want %v", got, want)
	}
}

func TestBuildMergedGlyphWidthArray(t *testing.T) {
	ttf, _ := buildGlyphTestFont(t)
	got := buildMergedGlyphWidthArray(ttf,
		map[rune]uint16{'A': 1, 'B': 2},
		map[uint16]string{2: "B", 5: "fi", 99: "out of range"},
		1000)
	want := pdf.Array{
		pdf.Integer(1), pdf.Array{pdf.Integer(600), pdf.Integer(700)},
		pdf.Integer(5), pdf.Array{pdf.Integer(900)},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("W = %v, want %v", got, want)
	}
}

// recordingSink captures the objects written by writeType0Font.
type recordingSink struct {
	next int
	objs map[int]pdf.Object
}

func (s *recordingSink) AllocObject() pdf.ObjectRef {
	s.next++
	return pdf.ObjectRef{Number: s.next}
}

func (s *recordingSink) WriteObject(ref pdf.ObjectRef, obj pdf.Object) error {
	if s.objs == nil {
		s.objs = make(map[int]pdf.Object)
	}
	s.objs[ref.Number] = obj
	return nil
}

func (s *recordingSink) stream(t *testing.T, ref pdf.Object) string {
	t.Helper()
	st, ok := s.objs[ref.(pdf.ObjectRef).Number].(pdf.Stream)
	if !ok {
		t.Fatalf("object %v is not a stream", ref)
	}
	zr, err := zlib.NewReader(bytes.NewReader(st.Content))
	if err != nil {
		t.Fatalf("zlib: %v", err)
	}
	data, err := io.ReadAll(zr)
	if err != nil {
		t.Fatalf("zlib: %v", err)
	}
	return string(data)
}

func TestWriteType0Font_WithGlyphsDrawnByID(t *testing.T) {
	ttf, data := buildGlyphTestFont(t)
	ttf.Encode("A")
	var buf strings.Builder
	writeGlyphs(&buf, ttf, 1000, []fontglyph.Glyph{{ID: 5, Text: "ffi", XAdvance: 900}}, 12)

	sink := &recordingSink{}
	fontRef := sink.AllocObject()
	if err := writeType0Font(sink, "Test", fontRef, ttf, data); err != nil {
		t.Fatalf("writeType0Font: %v", err)
	}

	type0 := sink.objs[fontRef.Number].(pdf.Dict)
	cmap := sink.stream(t, type0[pdf.Name("ToUnicode")])
	for _, want := range []string{"<0001> <0041>", "<0005> <006600660069>"} {
		if !strings.Contains(cmap, want) {
			t.Errorf("ToUnicode missing %q:\n%s", want, cmap)
		}
	}

	cid := sink.objs[type0[pdf.Name("DescendantFonts")].(pdf.Array)[0].(pdf.ObjectRef).Number].(pdf.Dict)
	wantW := pdf.Array{
		pdf.Integer(1), pdf.Array{pdf.Integer(600)},
		pdf.Integer(5), pdf.Array{pdf.Integer(900)},
	}
	if got := cid[pdf.Name("W")]; !reflect.DeepEqual(got, wantW) {
		t.Errorf("W = %v, want %v", got, wantW)
	}
}

// Without glyphs drawn by ID, writeType0Font keeps the rune-only output,
// including one ToUnicode line per rune when runes share a glyph.
func TestWriteType0Font_RuneOnlyUnchanged(t *testing.T) {
	runeMap := map[rune]uint16{'A': 1, ' ': 2, '\u00A0': 2}
	data := buildTestTTFData(3, []uint16{0, 600, 250}, runeMap)
	ttf, err := font.ParseTrueType(data)
	if err != nil {
		t.Fatal(err)
	}
	ttf.Encode("A \u00A0")

	sink := &recordingSink{}
	fontRef := sink.AllocObject()
	if err := writeType0Font(sink, "Test", fontRef, ttf, data); err != nil {
		t.Fatalf("writeType0Font: %v", err)
	}
	type0 := sink.objs[fontRef.Number].(pdf.Dict)
	cmap := sink.stream(t, type0[pdf.Name("ToUnicode")])
	// Compare as line sets: the order of lines for runes sharing a glyph
	// is not fixed in the rune-only output.
	if want := string(font.GenerateToUnicodeCMap(ttf.RuneToGID())); !sameLines(cmap, want) {
		t.Errorf("ToUnicode changed for rune-only text:\n%s\nwant\n%s", cmap, want)
	}
	if !strings.Contains(cmap, "<0002> <0020>") || !strings.Contains(cmap, "<0002> <00A0>") {
		t.Errorf("expected one line per rune:\n%s", cmap)
	}

	cid := sink.objs[type0[pdf.Name("DescendantFonts")].(pdf.Array)[0].(pdf.ObjectRef).Number].(pdf.Dict)
	wantW := buildGlyphWidthArray(ttf, ttf.RuneToGID(), 1000)
	if got := cid[pdf.Name("W")]; !reflect.DeepEqual(got, wantW) {
		t.Errorf("W = %v, want rune-only %v", got, wantW)
	}
}

// sameLines reports whether a and b hold the same lines, in any order.
func sameLines(a, b string) bool {
	la, lb := strings.Split(a, "\n"), strings.Split(b, "\n")
	sort.Strings(la)
	sort.Strings(lb)
	return reflect.DeepEqual(la, lb)
}
