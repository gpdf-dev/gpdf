package textshape

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/gpdf-dev/gpdf/internal/testfont"
	"github.com/gpdf-dev/gpdf/internal/testshaper"
	"github.com/gpdf-dev/gpdf/pdf/font"
)

func parse(t *testing.T, data []byte) *font.TrueTypeFont {
	t.Helper()
	f, err := font.ParseTrueType(data)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// testFaces returns a chain of a Latin face (a, b, space) and an Arabic
// face (ا, ب, space).
func testFaces(t *testing.T) []Face {
	latin := parse(t, testfont.Build(4, []uint16{0, 500, 600, 250}, map[rune]uint16{'a': 1, 'b': 2, ' ': 3}))
	arabic := parse(t, testfont.Build(4, []uint16{0, 300, 400, 200}, map[rune]uint16{'ا': 1, 'ب': 2, ' ': 3}))
	return []Face{{Key: "Latin", Font: latin, TT: latin}, {Key: "Arabic", Font: arabic, TT: arabic}}
}

type provider struct{ s font.Shaper }

func (p provider) TextShaper() font.Shaper { return p.s }

func TestOf(t *testing.T) {
	s := &testshaper.Shaper{}
	if Of(provider{s}) != s {
		t.Error("Of(provider) did not return its shaper")
	}
	if Of(42) != nil {
		t.Error("Of(non-provider) should be nil")
	}
}

func TestDirectionAndJoining(t *testing.T) {
	if Direction(0) != font.DirectionLTR || Direction(1) != font.DirectionRTL || Direction(2) != font.DirectionLTR {
		t.Error("Direction: even levels are LTR, odd RTL")
	}
	for _, r := range []rune{'ب', 'ܐ', 'ߊ', 'ࡀ', 'ᠠ', '𞤀'} {
		if !IsJoining(r) {
			t.Errorf("IsJoining(%U) = false", r)
		}
	}
	for _, r := range []rune{'a', 'א', '日', ' ', '1'} {
		if IsJoining(r) {
			t.Errorf("IsJoining(%U) = true", r)
		}
	}
	if !HasJoining([]rune("ab ب")) || HasJoining([]rune("ab")) {
		t.Error("HasJoining")
	}
}

func TestLineLevels(t *testing.T) {
	para := []rune("ab cd  ")
	levels := []uint8{2, 2, 1, 2, 2, 1, 2}
	got := LineLevels(para, levels, 3, 7, 1)
	if want := []uint8{2, 2, 1, 1}; !reflect.DeepEqual(got, want) {
		t.Errorf("LineLevels = %v, want %v", got, want)
	}
	if levels[6] != 2 {
		t.Error("LineLevels must not modify the paragraph levels")
	}
}

func TestReorder_NoOddLevels(t *testing.T) {
	if got := Reorder([]uint8{0, 2, 2, 0}); !reflect.DeepEqual(got, []int{0, 1, 2, 3}) {
		t.Errorf("Reorder = %v", got)
	}
}

func TestSplit(t *testing.T) {
	faces := testFaces(t)
	para := []rune("ab اب ab")
	levels := []uint8{0, 0, 0, 1, 1, 0, 0, 0}
	got := Split(para, levels, 0, len(para), faces)
	want := []Piece{
		{Face: 0, Start: 0, End: 3, Level: 0},
		{Face: 1, Start: 3, End: 5, Level: 1},
		{Face: 1, Start: 5, End: 6, Level: 0}, // the space stays in the Arabic face
		{Face: 0, Start: 6, End: 8, Level: 0},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Split =\n%v\nwant\n%v", got, want)
	}

	// A single face is used for everything, covered or not.
	got = Split(para, levels[2:5], 2, 5, faces[:1])
	want = []Piece{{Face: 0, Start: 2, End: 3, Level: 0}, {Face: 0, Start: 3, End: 5, Level: 1}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Split with one face =\n%v\nwant\n%v", got, want)
	}
}

func TestShapeAndAdvances(t *testing.T) {
	faces := testFaces(t)
	std, _ := font.NewStandard14Font("Helvetica")
	faces = append(faces, Face{Key: "Helvetica", Font: std})
	s := &testshaper.Shaper{
		GIDs:      map[rune]uint16{'ا': 1, 'ب': 2, 'a': 1},
		Advances:  map[uint16]int{1: 300, 2: 400, 7: 650},
		Ligatures: map[string]uint16{"اب": 7},
	}
	para := []rune("abاب")
	pieces := []Piece{
		{Face: 2, Start: 0, End: 2, Level: 0}, // standard font: not shaped
		{Face: 1, Start: 2, End: 4, Level: 1},
	}
	if err := Shape(s, para, pieces, faces); err != nil {
		t.Fatal(err)
	}
	if pieces[0].Glyphs != nil {
		t.Error("a standard font piece must not be shaped")
	}
	runs := s.Runs()
	if len(runs) != 1 || runs[0].Start != 2 || runs[0].End != 4 || runs[0].Direction != font.DirectionRTL ||
		runs[0].Face.Key != "Arabic" || len(runs[0].Face.Data) == 0 || len(runs[0].Paragraph) != 4 {
		t.Errorf("Shape run = %+v", runs)
	}

	adv := Advances(para, 0, 4, pieces, faces)
	// Helvetica a and b are 556/1000 em; the ligature's advance counts for
	// the first rune of its cluster.
	want := []float64{0.556, 0.556, 0.65, 0}
	for i := range want {
		if d := adv[i] - want[i]; d > 1e-9 || d < -1e-9 {
			t.Errorf("Advances = %v, want %v", adv, want)
			break
		}
	}
	if w := Width(para, pieces[1], faces); w < 0.6499 || w > 0.6501 {
		t.Errorf("Width = %v, want 0.65", w)
	}
}

func TestShape_ErrorAndEmpty(t *testing.T) {
	faces := testFaces(t)
	s := &testshaper.Shaper{Fail: "Arabic"}
	pieces := []Piece{{Face: 1, Start: 0, End: 1, Level: 1}}
	err := Shape(s, []rune("ب"), pieces, faces)
	if !errors.Is(err, testshaper.ErrShape) || !strings.Contains(err.Error(), `"Arabic"`) {
		t.Errorf("err = %v, want the shaper's error with the face key", err)
	}

	// A shaper that returns no glyphs still marks the piece as shaped.
	pieces = []Piece{{Face: 0, Start: 0, End: 0}}
	if err := Shape(&testshaper.Shaper{}, []rune("a"), pieces, faces); err != nil {
		t.Fatal(err)
	}
	if pieces[0].Glyphs == nil {
		t.Error("an empty result must be distinguishable from an unshaped piece")
	}
}

func TestGlyphTexts(t *testing.T) {
	para := []rune("xabcd")
	p := Piece{Start: 1, End: 5, Glyphs: []font.Glyph{
		{ID: 1, Cluster: 3}, // "cd" (a ligature): cluster 3 runs to the end
		{ID: 2, Cluster: 1}, // "ab": cluster 1 runs to cluster 3
		{ID: 3, Cluster: 1}, // second glyph of the cluster: no text
		{ID: 4, Cluster: 9}, // out of range: no text
	}}
	got := GlyphTexts(para, p)
	if want := []string{"cd", "ab", "", ""}; !reflect.DeepEqual(got, want) {
		t.Errorf("GlyphTexts = %q, want %q", got, want)
	}
}
