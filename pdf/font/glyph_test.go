package font

import (
	"encoding/binary"
	"strings"
	"testing"

	"github.com/gpdf-dev/gpdf/internal/fontglyph"
)

func TestEncodeGlyph_RecordsFirstNonEmptyText(t *testing.T) {
	ttf, _ := buildTestFont(t)

	if got := ttf.encodeGlyph(0x0102, ""); string(got) != "\x01\x02" {
		t.Errorf("encodeGlyph = %x, want 0102", got)
	}
	ttf.encodeGlyph(0x0102, "fi")
	ttf.encodeGlyph(0x0102, "other")
	ttf.encodeGlyph(5, "")

	used := ttf.usedGlyphSet()
	if got := used[0x0102]; got != "fi" {
		t.Errorf("text for 0x0102 = %q, want %q", got, "fi")
	}
	if got, ok := used[5]; !ok || got != "" {
		t.Errorf("glyph 5 = (%q, %v), want recorded with empty text", got, ok)
	}

	// The returned map is a copy.
	used[0x0102] = "changed"
	if ttf.usedGlyphSet()[0x0102] != "fi" {
		t.Error("usedGlyphSet must return a copy")
	}
	// Drawing by glyph ID does not touch the rune set.
	if len(ttf.UsedRunes()) != 0 {
		t.Errorf("UsedRunes = %v, want empty", ttf.UsedRunes())
	}
}

func TestGlyphAdvance(t *testing.T) {
	ttf, _ := buildTestFont(t)
	if w, ok := ttf.glyphAdvance(2); !ok || w != 700 {
		t.Errorf("glyphAdvance(2) = (%d, %v), want (700, true)", w, ok)
	}
	if _, ok := ttf.glyphAdvance(99); ok {
		t.Error("glyphAdvance out of range should report false")
	}
}

func TestFontglyphRegistered(t *testing.T) {
	ttf, _ := buildTestFont(t)
	if got := fontglyph.Encode(ttf, 1, "A"); string(got) != "\x00\x01" {
		t.Errorf("fontglyph.Encode = %x, want 0001", got)
	}
	if fontglyph.Used(ttf)[1] != "A" {
		t.Error("fontglyph.Used did not see the encoded glyph")
	}
	if w, ok := fontglyph.Advance(ttf, 1); !ok || w != 600 {
		t.Errorf("fontglyph.Advance(1) = (%d, %v), want (600, true)", w, ok)
	}
	if fontglyph.ToUnicodeCMap(map[uint16]string{1: "A"}) == nil {
		t.Error("fontglyph.ToUnicodeCMap returned nil")
	}
}

func TestGenerateToUnicodeCMapText(t *testing.T) {
	data := generateToUnicodeCMapText(map[uint16]string{
		7: "ffi",          // ligature: one glyph, three characters
		2: "A",            // plain
		9: "\U0001F600",   // supplementary plane
		4: "",             // no text: left out
		5: "\u0644\u0627", // lam-alef ligature
	})
	s := string(data)
	for _, want := range []string{
		"4 beginbfchar",
		"<0002> <0041>",
		"<0005> <06440627>",
		"<0007> <006600660069>",
		"<0009> <D83DDE00>",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("CMap missing %q:\n%s", want, s)
		}
	}
	if strings.Contains(s, "<0004>") {
		t.Error("glyph with empty text should be left out")
	}
	if i, j := strings.Index(s, "<0002>"), strings.Index(s, "<0009>"); i > j {
		t.Error("entries should be sorted by glyph ID")
	}

	if got := generateToUnicodeCMapText(map[uint16]string{1: ""}); got != nil {
		t.Error("all-empty mapping should produce nil")
	}
	if got := generateToUnicodeCMapText(nil); got != nil {
		t.Error("nil mapping should produce nil")
	}
}

// Runes sharing a glyph keep one bfchar line each, as before glyph-level
// text was supported: rune-only output must not change.
func TestGenerateToUnicodeCMap_SharedGlyphUnchanged(t *testing.T) {
	s := string(GenerateToUnicodeCMap(map[rune]uint16{' ': 3, '\u00A0': 3}))
	if !strings.Contains(s, "2 beginbfchar") ||
		!strings.Contains(s, "<0003> <0020>") ||
		!strings.Contains(s, "<0003> <00A0>") {
		t.Errorf("expected one line per rune:\n%s", s)
	}
}

func TestSubset_KeepsGlyphsDrawnByID(t *testing.T) {
	// Glyph 3 has no rune, like a ligature or a contextual form.
	data := buildMinimalTTFWithLocaGlyf(4, []uint16{0, 600, 700, 800}, map[rune]uint16{'A': 1, 'B': 2})
	ttf, err := ParseTrueType(data)
	if err != nil {
		t.Fatal(err)
	}
	ttf.encodeGlyph(3, "AB")
	ttf.encodeGlyph(200, "out of range") // ignored by Subset

	result, err := ttf.Subset([]rune{'A'})
	if err != nil {
		t.Fatalf("Subset: %v", err)
	}
	hmtx := tableMap(t, result)[tagHmtx]
	for gid, want := range map[int]uint16{1: 600, 2: 0, 3: 800} {
		if got := binary.BigEndian.Uint16(hmtx[gid*4:]); got != want {
			t.Errorf("glyph %d advance = %d, want %d", gid, got, want)
		}
	}
}
