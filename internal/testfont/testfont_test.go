package testfont

import (
	"testing"

	"github.com/gpdf-dev/gpdf/pdf/font"
)

func TestBuild(t *testing.T) {
	data := Build(4, []uint16{0, 600, 700}, map[rune]uint16{'A': 1, 'B': 2, '日': 3})
	if err := font.ValidateTrueType(data); err != nil {
		t.Fatalf("ValidateTrueType: %v", err)
	}
	ttf, err := font.ParseTrueType(data)
	if err != nil {
		t.Fatalf("ParseTrueType: %v", err)
	}
	if ttf.Name() != "TestFont" || ttf.NumGlyphs() != 4 || ttf.Metrics().UnitsPerEm != 1000 {
		t.Errorf("name %q, glyphs %d, upem %d", ttf.Name(), ttf.NumGlyphs(), ttf.Metrics().UnitsPerEm)
	}
	for r, want := range map[rune]uint16{'A': 1, 'B': 2, '日': 3, 'Z': 0} {
		if got := ttf.GlyphID(r); got != want {
			t.Errorf("GlyphID(%q) = %d, want %d", r, got, want)
		}
	}
	// Glyph 3 is past the widths given and shares the last advance.
	if w, _ := ttf.GlyphWidth('日'); w != 700 {
		t.Errorf("GlyphWidth(日) = %d, want 700", w)
	}
	if _, err := ttf.Subset([]rune{'A'}); err != nil {
		t.Errorf("Subset: %v", err)
	}
}

func TestBuildUPEM(t *testing.T) {
	ttf, err := font.ParseTrueType(BuildUPEM(2, []uint16{0, 1024}, map[rune]uint16{'A': 1}, 2048))
	if err != nil {
		t.Fatalf("ParseTrueType: %v", err)
	}
	if got := ttf.Metrics().UnitsPerEm; got != 2048 {
		t.Errorf("UnitsPerEm = %d, want 2048", got)
	}
}

func TestSearchRange(t *testing.T) {
	if got := testSearchRange(0); got != (testSearchRangeResult{}) {
		t.Errorf("testSearchRange(0) = %+v", got)
	}
	got := testSearchRange(5)
	if got.searchRange != 8 || got.entrySelector != 2 || got.rangeShift != 2 {
		t.Errorf("testSearchRange(5) = %+v", got)
	}
}
