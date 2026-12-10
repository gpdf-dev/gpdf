package font

// Direction is a text direction passed to a [Shaper].
type Direction int

const (
	// DirectionAuto lets the shaper detect the paragraph direction from
	// its first strong character (Unicode Bidi rules P2 and P3).
	DirectionAuto Direction = iota
	// DirectionLTR is left-to-right (Latin, CJK, ...).
	DirectionLTR
	// DirectionRTL is right-to-left (Arabic, Hebrew, ...).
	DirectionRTL
)

// Shaper does the script-specific work gpdf cannot do without external
// dependencies: resolving bidirectional embedding levels and shaping runs
// of text into positioned glyphs (contextual forms, ligatures, mark
// positioning). It is the hook for complex scripts such as Arabic,
// Hebrew and the Indic scripts. Line breaking, font selection (fallback)
// and the visual reordering of runs stay in gpdf, so text is laid out the
// same way with any shaper.
//
// gpdf stays free of dependencies: an implementation usually wraps a
// shaping engine, for example go-text/typesetting or HarfBuzz.
//
// Implementations must be safe for concurrent use. A shaper may be shared
// between documents.
type Shaper interface {
	// BidiLevels resolves the embedding level of each rune of a paragraph,
	// following the Unicode Bidirectional Algorithm (UAX #9) up to rule
	// L1. dir is the paragraph direction; with DirectionAuto the shaper
	// detects it (rules P2 and P3). It returns one level per rune of
	// paragraph and the resolved paragraph level (0 for left-to-right,
	// 1 for right-to-left).
	BidiLevels(paragraph []rune, dir Direction) (levels []uint8, paragraphLevel uint8)

	// Shape shapes one run: a range of a paragraph with a single
	// embedding level, a single face and a single style. The whole
	// paragraph is passed so the shaper can use the surrounding text as
	// context. A run may mix scripts; mirroring of brackets (rule L4) is
	// done by the shaper from run.Direction.
	//
	// It returns the glyphs in visual order, left to right. An error (for
	// example a font the engine cannot parse) makes document generation
	// fail rather than drop the text.
	Shape(run ShapeRun) ([]Glyph, error)
}

// ShapeRun is a run of text to shape.
type ShapeRun struct {
	// Paragraph is the whole paragraph, in logical order.
	Paragraph []rune
	// Start and End delimit the run to shape: Paragraph[Start:End].
	Start, End int
	// Face is the font to shape with.
	Face ShapeFace
	// Direction is the direction of the run: DirectionLTR or
	// DirectionRTL, never DirectionAuto.
	Direction Direction
	// Language is the BCP 47 language of the text, or "" when unknown.
	Language string
}

// ShapeFace is a font a [Shaper] shapes with.
type ShapeFace struct {
	// Key is the name the font is registered under, including its variant
	// (e.g. "NotoNaskhArabic-Bold"). It is stable and unique within one
	// document, but two documents may register different fonts under the
	// same key: a cache shared between documents must also key on Data.
	Key string
	// Data is the raw font file. It is the same slice for the lifetime of
	// the document and must not be modified.
	Data []byte
}

// Glyph is one positioned glyph produced by a [Shaper]. Distances are in
// the font design units of the face.
type Glyph struct {
	// ID is the glyph index in the font.
	ID uint16
	// Cluster is the index in ShapeRun.Paragraph of the first rune of the
	// cluster the glyph belongs to. gpdf derives the text of each glyph
	// from it, so that the text can be searched and copied.
	Cluster int
	// XAdvance is the distance the pen moves after the glyph.
	XAdvance int
	// XOffset and YOffset shift the glyph from the pen position without
	// moving the pen (mark positioning, for example). YOffset is positive
	// upwards.
	XOffset, YOffset int
}
