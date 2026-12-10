package font

import "github.com/gpdf-dev/gpdf/internal/fontglyph"

// Glyph-ID level access for the renderer. These stay unexported until the
// public shaping API (issue #55) is settled; package fontglyph is the
// internal entry point.
func init() {
	fontglyph.Register(fontglyph.Impl{
		Encode: func(f any, gid uint16, text string) []byte {
			return f.(*TrueTypeFont).encodeGlyph(gid, text)
		},
		Used: func(f any) map[uint16]string {
			return f.(*TrueTypeFont).usedGlyphSet()
		},
		Advance: func(f any, gid uint16) (int, bool) {
			return f.(*TrueTypeFont).glyphAdvance(gid)
		},
		ToUnicodeCMap: generateToUnicodeCMapText,
		Data: func(f any) []byte {
			return f.(*TrueTypeFont).data
		},
	})
}

// glyphAdvance returns the advance width of a glyph, by glyph ID, in font
// design units.
func (ttf *TrueTypeFont) glyphAdvance(gid uint16) (int, bool) {
	if int(gid) >= len(ttf.hmtxTbl.advanceWidths) {
		return 0, false
	}
	return int(ttf.hmtxTbl.advanceWidths[gid]), true
}

// encodeGlyph encodes a glyph chosen by a shaper for a PDF content stream
// and records it for subsetting and for the ToUnicode map. text is the
// source text the glyph stands for; the first non-empty text recorded for
// a glyph wins.
func (ttf *TrueTypeFont) encodeGlyph(gid uint16, text string) []byte {
	if ttf.usedGlyphs == nil {
		ttf.usedGlyphs = make(map[uint16]string)
	}
	if prev, ok := ttf.usedGlyphs[gid]; !ok || prev == "" {
		ttf.usedGlyphs[gid] = text
	}
	return []byte{byte(gid >> 8), byte(gid & 0xFF)}
}

// usedGlyphSet returns a copy of the glyphs recorded with encodeGlyph, with
// the text each one stands for (empty when unknown).
func (ttf *TrueTypeFont) usedGlyphSet() map[uint16]string {
	result := make(map[uint16]string, len(ttf.usedGlyphs))
	for gid, text := range ttf.usedGlyphs {
		result[gid] = text
	}
	return result
}
