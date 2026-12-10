# Fonts

gpdf supports TrueType font embedding with automatic subsetting. Custom fonts enable CJK text rendering, brand-specific typography, and Unicode coverage beyond standard PDF fonts.

## Registering Fonts

### Builder API

```go
fontData, err := os.ReadFile("NotoSansJP-Regular.ttf")
if err != nil {
    panic(err)
}

doc := template.New(
    template.WithFont("NotoSansJP", fontData),
    template.WithDefaultFont("NotoSansJP", 12),
)
```

### Multiple Fonts

Register multiple font families and variants:

```go
regular, _ := os.ReadFile("NotoSansJP-Regular.ttf")
bold, _ := os.ReadFile("NotoSansJP-Bold.ttf")

doc := template.New(
    template.WithFont("NotoSansJP", regular),
    template.WithFont("NotoSansJP-Bold", bold),
    template.WithDefaultFont("NotoSansJP", 12),
)
```

Use the `FontFamily` text option to switch fonts within a document:

```go
c.Text("Regular text")  // uses default font
c.Text("Bold text", template.FontFamily("NotoSansJP-Bold"), template.Bold())
```

### With JSON/Template

Pass font options alongside `FromJSON` or `FromTemplate`:

```go
doc, err := template.FromJSON(schema, data,
    template.WithFont("NotoSansJP", fontData),
    template.WithDefaultFont("NotoSansJP", 12),
)
```

## Font Fallback

A font rarely covers every script. `WithFallbackFonts` lists registered font families to use, in order, for characters the requested font has no glyph for. Each character is drawn with the first font that has it, so mixed text such as `"Invoice 請求書"` needs no splitting into separate elements:

```go
jp, _ := os.ReadFile("NotoSansJP-Regular.ttf")
kr, _ := os.ReadFile("NotoSansKR-Regular.ttf")

doc := template.New(
    template.WithFont("NotoSansJP", jp),
    template.WithFont("NotoSansKR", kr),
    template.WithFallbackFonts("NotoSansJP", "NotoSansKR"),
)

// Latin in Helvetica, Japanese in NotoSansJP, Korean in NotoSansKR.
c.Text("Invoice 請求書 / 서울 지점")
```

The same option works with `FromJSON`, `FromTemplate` and `OpenExisting` (overlays).

- The requested font can be a registered TrueType font or a standard font such as Helvetica. Fallback families must be registered with `WithFont`.
- Text is measured and wrapped with the fonts it is drawn with, so alignment and line breaks stay correct.
- A fallback is used in the same face as the requested font: bold text in `"Roboto-Bold"` falls back to `"NotoSansJP-Bold"` when registered. Otherwise the base family is used with bold/italic simulated.
- Clusters are never split across fonts: a combining mark, ZWJ/ZWNJ, variation selector or emoji modifier stays in the font of the character before it when that font has it. Spaces do the same, so a space between two Japanese words stays in the Japanese font.
- A character no font has is drawn as the requested font's missing glyph, as without fallback.

## Complex Scripts and Right-to-Left Text

Arabic, Hebrew and the Indic scripts need more than one glyph per character: letters change shape with their neighbours, combine into ligatures, carry positioned marks, and right-to-left text is reordered for display. gpdf has no external dependencies, so it does not do this itself: `WithShaper` plugs in a shaper, usually a wrapper around a shaping engine such as go-text/typesetting or HarfBuzz.

```go
arabic, _ := os.ReadFile("NotoNaskhArabic-Regular.ttf")

doc := gpdf.NewDocument(
    gpdf.WithFont("NotoNaskhArabic", arabic),
    gpdf.WithFallbackFonts("NotoNaskhArabic"),
    gpdf.WithShaper(myShaper), // implements gpdf.Shaper
)

c.Text("فاتورة رقم 1024", template.RTL(), template.AlignRight())
```

In JSON, set the paragraph direction with `"direction": "auto" | "ltr" | "rtl"` in `style`; the shaper is passed as an option to `FromJSON`.

- **Direction** is set per paragraph (`template.Direction(d)`, `template.RTL()`, or the RichText block style). The default, `DirectionAuto`, takes it from the first strong character. Direction does not change alignment: right-to-left text is usually also set with `AlignRight`.
- **Bidirectional text** is resolved for the whole paragraph, then each line is reordered for display, so numbers and Latin words inside Arabic text land in the right place, also on wrapped lines.
- **Shaping**: text in registered TrueType fonts is measured, wrapped and drawn through the shaper, each run with the whole paragraph as context, so a style change inside a word (one bold letter) keeps the letters joined. Text in a standard font such as Helvetica is not shaped, but is still reordered.
- **Copy and search**: each shaped line carries its text in logical order (`/ActualText`), and ligatures map back to all the characters they stand for.
- **Letter spacing** is not applied to scripts whose letters join (Arabic, Syriac, N'Ko, Mongolian, ...), since it would break the joins; other text keeps it.
- **Errors**: when the shaper fails (for example on a font its engine cannot parse), `Generate` returns the error with the font name instead of dropping the text.
- **Without a shaper**, `Direction` and `RTL()` have no effect and text is drawn as before.

A shaper implements two methods:

```go
type Shaper interface {
    // Embedding levels per rune (Unicode Bidi, UAX #9, up to rule L1)
    // and the resolved paragraph level.
    BidiLevels(paragraph []rune, dir Direction) (levels []uint8, paragraphLevel uint8)
    // Glyphs of run.Paragraph[run.Start:run.End] in visual order.
    Shape(run ShapeRun) ([]Glyph, error)
}
```

gpdf keeps line breaking, font fallback and reordering, so the shaper only resolves levels and shapes one run at a time (one font, one level). It must be safe for concurrent use; a shaper shared between documents that caches parsed fonts should key the cache on the font data, since `ShapeFace.Key` is unique only within one document.

## Font Subsetting

gpdf automatically subsets embedded fonts. Only the glyphs actually used in the document are included in the PDF output. This dramatically reduces file size, especially for CJK fonts which can be 10-20 MB unsubsetted.

The subsetting process:
1. Track all Unicode codepoints used in the document
2. Map codepoints to glyph IDs via the font's `cmap` table
3. Resolve composite glyph dependencies
4. Extract only the required glyph outlines
5. Build a minimal TrueType font file
6. Generate a ToUnicode CMap for text extraction/search

## CJK Support

gpdf has first-class support for Japanese, Chinese, and Korean text:

### Line Breaking

- **Word wrapping** at spaces (for Latin text)
- **Character-level wrapping** for CJK characters
- **Kinsoku rules** for Japanese (prohibits certain characters at line start/end)

### Example with Japanese Text

```go
fontData, _ := os.ReadFile("NotoSansJP-Regular.ttf")

doc := template.New(
    template.WithPageSize(document.A4),
    template.WithFont("NotoSansJP", fontData),
    template.WithDefaultFont("NotoSansJP", 12),
)

page := doc.AddPage()
page.AutoRow(func(r *template.RowBuilder) {
    r.Col(12, func(c *template.ColBuilder) {
        c.Text("請求書", template.FontSize(24), template.Bold())
        c.Text("株式会社テスト")
        c.Text("東京都渋谷区1-2-3")
    })
})
```

### QR Codes with CJK

QR codes natively support Unicode content:

```go
c.QRCode("こんにちは世界", template.QRSize(document.Mm(30)))
```

## Font Metrics

gpdf uses TrueType font metrics for accurate text measurement:

- **Ascender/Descender**: Vertical extent of the font
- **Line gap**: Extra space between lines
- **Cap height / X-height**: Heights of uppercase/lowercase letters
- **Glyph widths**: Per-character advance widths for precise layout

These metrics are used internally by the layout engine for:
- Text width measurement
- Line breaking decisions
- Vertical spacing calculations

## How Font Resolution Works

When rendering text, gpdf resolves fonts in this order:

1. **Explicit font**: If `FontFamily("name")` is set, use that font
2. **Variant matching**: Try to match weight (bold) and style (italic) variants
   - E.g., if family is "Helvetica" and text is bold, try "Helvetica-Bold" first
3. **Base family fallback**: Fall back to the base family name
4. **Per-character fallback**: With `WithFallbackFonts`, characters the resolved font lacks are drawn with the first fallback font that has them
5. **Shaping**: With `WithShaper`, runs of text in TrueType fonts are shaped into glyphs and reordered by direction
6. **Approximate metrics**: If no matching font is registered, use approximate metrics based on standard font characteristics

## Supported Font Formats

| Format | Supported | Notes |
|---|---|---|
| TrueType (.ttf) | Yes | Full support with subsetting |
| OpenType (.otf) | Partial | TrueType-outline OpenType fonts work |
| WOFF/WOFF2 | No | Decompress to TTF first |
| Type 1 | No | -- |

## Best Practices

1. **Always embed fonts for CJK**: Standard PDF fonts don't include CJK glyphs
2. **Use subsetting**: gpdf does this automatically -- no action needed
3. **Set a default font**: Use `WithDefaultFont` to avoid falling back to approximate metrics
4. **Register variants separately**: Bold and italic are separate font files in TrueType
5. **Prefer Noto fonts**: Google's Noto font family provides excellent Unicode coverage and is freely available

## Recommended Fonts

| Font | Coverage | License | Use Case |
|---|---|---|---|
| Noto Sans JP | Japanese + Latin | OFL | General Japanese documents |
| Noto Sans SC | Simplified Chinese + Latin | OFL | Chinese documents |
| Noto Sans KR | Korean + Latin | OFL | Korean documents |
| Noto Sans | Latin, Cyrillic, Greek | OFL | Western documents |
| Inter | Latin | OFL | Modern UI-style documents |

## See Also

- [Styling](06-styling.md) -- Font size, weight, and style options
- [Elements](05-elements.md) -- Using fonts with text elements
- [Architecture](10-architecture.md) -- Font subsystem internals
