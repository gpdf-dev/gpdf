// Package fontglyph gives gpdf's renderer glyph-ID level access to
// TrueType fonts: drawing a glyph chosen by a text shaper, reading its
// advance, and building a ToUnicode map in which one glyph stands for
// several characters.
//
// It is used to draw text shaped by a font.Shaper. Package font registers
// its implementation here instead of exporting these methods.
package fontglyph

// Glyph is one positioned glyph, as produced by a text shaper. Advances
// and offsets are in font design units.
type Glyph struct {
	// ID is the glyph ID in the font.
	ID uint16
	// Text is the source text the glyph stands for: usually one character,
	// several for a ligature, empty for a glyph that adds no text (for
	// example the second half of a split vowel).
	Text string
	// XAdvance is how far the pen moves after the glyph.
	XAdvance int
	// XOffset and YOffset shift the glyph from the pen position without
	// moving the pen (mark positioning).
	XOffset, YOffset int
}

// Impl is the implementation registered by package font. Font values are
// *font.TrueTypeFont; they are typed as any to avoid an import cycle.
type Impl struct {
	// Encode records gid (standing for text) as used by font f, for
	// subsetting and the ToUnicode map, and returns its content-stream
	// encoding.
	Encode func(f any, gid uint16, text string) []byte
	// Used returns a copy of the glyphs recorded with Encode, with the
	// text each one stands for.
	Used func(f any) map[uint16]string
	// Advance returns the advance width of gid in font design units.
	Advance func(f any, gid uint16) (int, bool)
	// ToUnicodeCMap builds a ToUnicode CMap stream from glyph-to-text
	// mappings. Glyphs with empty text are left out; it returns nil when
	// nothing is left.
	ToUnicodeCMap func(mapping map[uint16]string) []byte
	// Data returns the raw font file f was parsed from. It must not be
	// modified.
	Data func(f any) []byte
}

var impl Impl

// Register installs the implementation. It is called once by package font
// during initialization.
func Register(i Impl) { impl = i }

// Encode records gid as used by f and returns its content-stream encoding.
func Encode(f any, gid uint16, text string) []byte { return impl.Encode(f, gid, text) }

// Used returns the glyphs recorded for f with [Encode].
func Used(f any) map[uint16]string { return impl.Used(f) }

// Advance returns the advance width of gid in f, in font design units.
func Advance(f any, gid uint16) (int, bool) { return impl.Advance(f, gid) }

// ToUnicodeCMap builds a ToUnicode CMap stream from glyph-to-text mappings.
func ToUnicodeCMap(mapping map[uint16]string) []byte { return impl.ToUnicodeCMap(mapping) }

// Data returns the raw font file f was parsed from. It must not be
// modified.
func Data(f any) []byte { return impl.Data(f) }
