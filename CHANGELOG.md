# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/),
and this project adheres to [Semantic Versioning](https://semver.org/).

## [Unreleased]

## [1.0.21] - 2026-12-24

### Added
- `WithFallbackFonts` searches registered fonts in order for characters missing from the requested font. Measurement, wrapping and rendering use the same fallback fonts (#63)
- `WithShaper` connects an external text shaper for complex scripts and bidirectional text. Set paragraph direction with `template.Direction`, `template.RTL()` or the JSON `direction` property. Wrapped lines retain the paragraph direction, and shaped text remains searchable and selectable (#55, #61, #64)
  - Thanks to @AhmedSafwat1 for the proposal, reference implementation, bidi test cases and verification against HarfBuzz

### Fixed
- Translucent PNG pixels appeared too dark because opacity was applied twice. The embedded image now stores the colour separately from the opacity mask (#62, #65)
  - Thanks to @256dpi for the report and @AmmarBasha2011 for the fix

## [1.0.20] - 2026-11-27

### Fixed
- Overlaying (`ExistingDocument.Overlay` / `EachPage`) and form flattening (`FlattenForms`) removed the page's own text on PDFs from LibreOffice and Ghostscript. These write the page's `/Font` (and often `/XObject` and `/ExtGState`) as indirect objects, and the overlay's `/Font` replaced them instead of being merged in, so the original text could no longer be drawn. Indirect resource dictionaries are now merged, and the shared original is left unmodified (#53)
  - Thanks to @jayhemnani9910 for the report and the fix

## [1.0.19] - 2026-11-25

### Fixed
- A table that started with less room than one row at the bottom of a page drew all its rows on top of each other there and reported no overflow, so the enclosing row (`BreakAvoid`, as every template row is) was never moved to the next page. A row whose cell does not fit is now treated as not fitting: later rows continue on the next page as before, and when not even the first row fits below content already on the page, the whole table moves to the next page. A table at the top of a page whose first row is taller than the page is still placed (clipped) instead of failing with `layout.ErrContentDoesNotFit` (#56)
  - Thanks to the analysis in #56, whose cause and fix direction this follows

## [1.0.18] - 2026-11-20

### Added
- `pdf.Writer.EnableBinaryComment`, `Writer.Info` and `Writer.HasTrailerEntry`, used by `pdfa.Apply` and available to other `WithWriterSetup` hooks (#54)

### Fixed
- `gpdf.WithPDFA` output failed veraPDF even with an embedded TrueType font. PDF/A files now get the binary comment after the `%PDF-` header (ISO 19005 6.1.2) and a trailer `/ID` (6.1.3), and for PDF/A-1b the XMP metadata and the Info dictionary are kept in sync, so `pdf:Producer` is no longer empty when `pdfa.WithMetadata` is passed (6.7.3). A4 documents with an embedded font now pass veraPDF 1.30.4 for both PDF/A-1b and PDF/A-2b. Output without `WithPDFA` is byte-for-byte unchanged (#54)

## [1.0.17] - 2026-11-10

### Added
- `layout.(*Paginator).PaginateWithError` and the `layout.ErrContentDoesNotFit` sentinel error

### Fixed
- `Generate` / `Render` hung forever when content could not fit even on an empty page — a zero page size, margins larger than the page (e.g. the default 20 mm margins on a 50 × 30 mm label), a body area shorter than one line of text, or a header/footer taller than the page. They now return an error wrapping `layout.ErrContentDoesNotFit` that reports the body-area and page dimensions. `Paginate` keeps its signature and stops instead of looping (#52)
- Text that continued onto the next page had its forced line breaks (`\n`) collapsed into spaces, and a space inserted at every CJK or mid-word line break of the overflow. The overflow is now sliced from the source text, so `"line five\nline six"` stays on two lines on page 2

## [1.0.16] - 2026-11-10

### Added
- `schema/gpdf-json-spec.{en,ja}.md`: a single-file JSON spec (prose, JSON Schema, verified examples) meant to be handed to an AI that writes gpdf JSON, covering the write → validate → render → inspect loop and inputs gpdf silently drops. `schema/spec_test.go` keeps the schema, examples and spec in sync with the Go decoder
- README: rendered sample gallery (invoice, Japanese invoice, report, QR/barcode) and links to gpdf.dev at the top of all 6 READMEs; `_examples/showcase` and `scripts/readme-images.sh` regenerate the thumbnails

### Fixed
- `schema/gpdf.schema.json`: 11 fields the JSON decoder accepts were rejected by `additionalProperties: false` — `style.padding` / `paddings`, `image.minWidth` / `minHeight` / `border` / `background`, `table.columnAlign` / `border` / `cellBorder` / `borderCollapse` / `background`
- Font subsetting now actually shrinks embedded TrueType fonts. Previously unused glyph outlines were only zeroed and every table was kept, so variable CJK fonts (e.g. Noto Sans JP/SC/KR from Google Fonts) embedded their full `gvar` table — about 3 MB per font even for a few characters. `SubsetTrueType` now drops tables PDF renderers never use (OpenType layout, font variations, vertical metrics, …), rebuilds `glyf` / `loca` with only the used outlines, zeroes unused `hmtx` entries and strips glyph names from `post`; `(*TrueTypeFont).Subset` additionally rebuilds `cmap` for just the used characters. Glyph IDs are unchanged and rendering is pixel-identical
  - A 97-character Japanese document: embedded font 3.0 MB → 11 KB; `Generate` ~105 ms → ~2 ms, 23.8 MB → 3.2 MB allocated

## [1.0.15] - 2026-11-09

### Added
- Rounded corners: `BorderRadius` on `document.Style` / `document.BoxStyle`. Backgrounds are filled as a rounded rectangle (cubic Bézier corners), uniform borders are stroked along the rounded shape (mixed borders keep square corners), and images are clipped to it. The radius is clamped to half the width and height (#46)
  - Builder: `WithBoxRadius`, `WithImageRadius`, `WithTextRadius`; JSON / Go template: `borderRadius` on `box`, `image` and `style`
  - Thanks to the patch proposed in #46, whose API this follows
- Opacity: `Opacity` on `document.Style` / `document.BoxStyle`, rendered with an ExtGState (`/ca`, `/CA`) so fills, strokes, text and images all honor it — also in `gpdf.Open(...).Overlay` / `EachPage`, so overlay text no longer has to hide the page beneath it (#41)
  - Builder: `WithTextOpacity`, `WithImageOpacity`, `WithBoxOpacity`; JSON / Go template: `opacity` on `box`, `image` and `style`
  - A child with its own opacity replaces the inherited value rather than multiplying it. PDF/A-1 forbids transparency
- Hyperlinks: `Link` (URI) on `document.Style` / `document.BoxStyle`, written as `/Link` annotations with a URI action. Wrapped text gets one clickable area per line, and rich-text spans can link individually. Links also work in overlays (#34)
  - Builder: `ColBuilder.Link(text, url, opts...)` (blue + underlined by default), `WithTextLink`, `WithImageLink`, `WithBoxLink`; JSON / Go template: `{"type": "link", "content": ..., "style": {"link": ...}}` and `link` on `box`, `image` and `style`
  - `pdf.PageObject.Annots` and `pdf.Modifier.AddAnnotations` for writing page annotations
- Page backgrounds: `template.WithBackgroundColor` and `template.WithBackgroundImage(data, BackgroundFit(...), BackgroundOpacity(...))` (also re-exported from `gpdf`) draw a full-page color and/or image beneath the content of every page, including overflow pages. The image is centered and defaults to `FitCover` (#36)
  - Model: `document.PageBackground`, `document.Page.Background`, `layout.PageLayout.Background`; JSON / Go template: `page.background` (`color`, `image`, `fit`, `opacity`)
- SVG images: `ColBuilder.Image` (and `WithBackgroundImage`) accept SVG data, detected from the content, and embed it as resolution-independent vector graphics — a PDF Form XObject placed exactly like a raster image, deduplicated per document and also supported in overlays (#12)
  - New zero-dependency package `svg`: path data (all commands incl. arcs), rect/circle/ellipse/line/polyline/polygon, g/use/symbol/defs/switch/nested svg, transforms, viewBox + `preserveAspectRatio` (meet / none), fill/stroke properties incl. dashes, caps, joins and opacities, presentation attributes, `style` attributes and `<style>` sheets with tag/.class/#id selectors, CSS colors incl. named colors and `currentColor`
  - Not supported (ignored): text, embedded raster images, clip paths, masks, filters, markers, patterns. Gradients are approximated by their first stop color. One SVG user unit (px) maps to one point, matching gpdf's 72 DPI raster images
  - `document.ImageSVG`; unparseable SVG is skipped by the builder instead of failing the document
  - JSON / Go template: `image.src` additionally accepts inline SVG markup and non-base64 data URIs (`data:image/svg+xml;utf8,…`)
  - `_examples/{builder,json,gotemplate}/46_svg_test.go` with shared golden (SVG fixtures in `_examples/testdata/svg/`), and a fuzz test for the SVG parser
- `schema/gpdf.schema.json`: `background` definition, `link` element type, and `borderRadius` / `opacity` / `link` on `style`, `image` and `box`
- Example tests `_examples/{builder,json,gotemplate}/{42_border_radius,43_opacity,44_links,45_page_background}_test.go` with shared goldens (the JSON / Go template output is byte-identical to the Builder API), and a `visual_effects` case in `_validation`
- Documents that don't use the new options render byte-for-byte as before; all existing goldens are unchanged

## [1.0.14] - 2026-11-09

### Added
- JSON schema / Go template: `richText` element for paragraphs with mixed inline styles, equivalent to `ColBuilder.RichText` (#43)
  - Usable as a column shorthand (`"richText": {...}`) or as an element (`{"type": "richText", "richText": {...}}`). `style` is the paragraph-level style and the base style of every fragment; each fragment's `style` is applied on top of it
  - `_examples/{builder,json,gotemplate}/40_rich_text_test.go` with shared golden — the JSON output is byte-identical to the Builder API
- JSON schema / Go template: `box` element, a styled container (width, height, padding, margin, background, border) that stacks nested elements vertically, equivalent to `ColBuilder.Box`. Boxes can be nested (#42)
  - `_examples/{builder,json,gotemplate}/41_box_test.go` with shared golden
- Full ISO 216 / ISO 269 page sizes: `A0`–`A10`, `B0`–`B10`, `C0`–`C10` and `DL` in `document` and re-exported from `gpdf`; the JSON `page.size` accepts the same names (#32)
- `document.Size.Landscape()` returns the landscape orientation of a size, e.g. `document.A4.Landscape()`; the JSON schema gains `page.orientation` (`"portrait"` / `"landscape"`) (#33)
- `schema/gpdf.schema.json`: definitions for `richText`, `box`, `border`, the new page sizes and `orientation`

### Fixed
- The current page number in a repeated header/footer no longer stays at `1` on automatically paginated overflow pages (#44)
  - `document/layout/paging.go`: header/footer nodes are laid out once and the same `*document.Text` is shared by every page, so `ResolvePageNumbers` replacing the placeholder in place made page 1's number stick on every following page. Placeholders are now resolved on a per-page copy of the text node (copy-on-write); the caller's `Document` is no longer mutated, so it can also be rendered again
  - `document/layout/layout_test.go`, `template/pagenumber_test.go`: regression tests covering shared nodes and a footer across 3+ auto-generated pages
  - `_examples/testdata/golden/37_row_break_avoid.pdf` regenerated: its second page previously showed page number `1`
- Page numbers (`PageNumber` / `TotalPages`) in a narrow column are no longer printed as fragments of the internal placeholder (e.g. `?GP`, `DF`, `_P` …), and centered / right-aligned page numbers are now actually centered / right-aligned
  - `document/layout/flow.go`: lines were wrapped and measured using the 11-character placeholder sentinel, so a narrow column split it into pieces that `ResolvePageNumbers` could no longer recognise, and alignment offsets were computed from the sentinel's width (a right-aligned number sat ~50pt left of the margin). Placeholders are now wrapped and measured as a single-digit stand-in and restored in each line's content
  - `document/layout/paging.go`: new `ResolvePageNumbersWithFonts` re-measures resolved lines and keeps centered lines on their center and right-aligned lines on their right edge; `ResolvePageNumbers` is kept and behaves as before. The builder and overlay pipelines use the new function
  - Goldens regenerated where only the page-number position changed: `26_page_number`, `37_row_break_avoid`, `component/02_report`, `json/00_overview`
- A nested box is no longer stretched over its parent's bottom padding and border when a row's columns are equalized in height
  - `document/layout/block.go`: `stretchLastChild` extended the last child to the parent's full height, ignoring that children are placed inside the parent's padding and border. It now stops at the parent box's bottom margin + border + padding
- A multi-page table preceded by other rows no longer moves entirely to the next page, leaving the first page mostly blank. Since #24 every row was `BreakInside=BreakAvoid`, so a row containing a table that did not fit in the remaining space was deferred as a whole; the table now starts on the current page, repeats its header on each page, and renders every body row exactly once (#45, #47)
  - `template/grid.go`: `RowBuilder.build()` keeps `BreakAvoid` for ordinary rows but uses `BreakAuto` for rows that contain a table (tables paginate themselves)
  - Example tests: `_examples/{builder,json,gotemplate}/39_table_after_content_test.go` with shared golden

## [1.0.13] - 2026-09-04

### Fixed
- Overlay text drawn in a font registered via `WithFont` is now embedded as a Type0/Identity-H composite font, so non-Latin scripts (Arabic, CJK, Cyrillic, …) render correctly instead of as `?` (#37)
  - `document/render/overlay.go`: `renderText` emitted the raw UTF-8 bytes as a literal string (`(…) Tj`) while `WriteOverlayToModifier` registered the font as a bare `/Subtype /TrueType` dict with no `/Encoding`, `/Widths` or `/FirstChar`. Viewers read those bytes as single-byte codes and substituted a glyph for each one. Overlay text in a registered TrueType font is now encoded as big-endian glyph IDs (`<…> Tj`), matching what the normal render path has always done.
  - `document/render/overlay.go`: new `OverlayFontRegistry` allocates one font object per family across every `Overlay` call, and `ExistingDocument.Save` flushes it once. A font used on many pages is therefore embedded a single time and subsetted over all glyphs the document actually uses, instead of once per page.
  - `document/render/overlay.go`: bold/italic variants with no dedicated registered face now fall back to the base family's embedded font rather than silently degrading to Helvetica, mirroring `PDFRenderer.resolveTextFont`.
  - `document/render/pdftarget.go`: the Type0/CIDFont writer (`writeType0Font`, `writeFontDescriptor`, `writeCIDFont`, `writeToUnicodeCMap`, `writeCompressedStream`, `subsetFontData`) is now written against an `objectSink` interface so it serves both `pdf.Writer` (new documents) and `pdf.Modifier` (incremental updates) instead of being duplicated.
  - `document/render/overlay_test.go`, `template/overlay_test.go`: regression coverage for glyph-ID encoding, the variant fallback, the emitted `/Type0` + `/Identity-H` + `/FontFile2` structure, and single embedding across pages
  - `_validation/validation_test.go`: `TestOverlayEmbeddedFont` validates an overlay-with-embedded-font PDF through pdfcpu
- `ParseSignatureInfo` no longer truncates a CMS blob whose DER ends in a zero byte, which made ECDSA signature verification fail intermittently
  - `signature/verify.go`: `extractContentsHex` stripped the fixed-width `/Contents` placeholder padding with `strings.TrimRight(hex, "0")`, so a signature whose own final byte was `0x00` came back one byte short and failed to parse as `asn1: syntax error: data truncated`. The outer DER tag-length header is now read to slice off exactly the signature, whatever it ends with. An all-zero placeholder is also rejected with a clear message instead of reaching the ASN.1 parser.
  - This affected ECDSA in practice — its DER length and trailing byte vary per signature, so roughly 1 in 256 signatures hit it, which showed up as a flaky `TestSign_WithTimestamp_ECDSA` in CI. RSA was unaffected because its signature length is fixed.
  - `signature/sign_test.go`: deterministic coverage for a payload ending in `0x00`, long-form DER lengths, and malformed contents

## [1.0.12] - 2026-09-03

### Fixed
- Reader now supports compressed object streams (`/ObjStm`) and predictor-encoded streams, so PDFs written with a cross-reference stream — the default for most modern producers — can be opened, overlaid and merged instead of failing with `pdf: object N not found in xref` (#35)
  - `pdf/objstm.go`: new `/ObjStm` reader — decodes the stream body, parses the `N` object-number/offset header pairs up to `/First`, and resolves objects from it. Decoded streams are cached so sibling objects do not re-inflate the same body, and each object is parsed from its own bounded slice of the body.
  - `pdf/reader.go`: `parseXRefEntries` now records type-2 cross-reference entries, `GetObject` resolves them through the object stream, and `MaxObjectNumber` counts them — so `gpdf.Open`, `gpdf.Merge` and `Overlay` all work on these files. Entries from a newer xref section keep winning over an older `/Prev` section.
  - `pdf/predictor.go`: `/DecodeParms` predictor support (PNG predictors 10–15 and the TIFF predictor 2). Real cross-reference streams are almost always written with `/Predictor 12`, so without this the decoded xref entries were garbage.
  - `pdf/objstm_test.go`, `pdf/predictor_test.go`: coverage for object-stream reads, merging an object-stream PDF, stale xref indices, newest-section-wins precedence, and each predictor filter type
- Incremental update xref entries are now exactly 20 bytes, so the output of `Open` → `Overlay` → `Save` is no longer reported as damaged by strict readers
  - `pdf/modifier.go`: `writeIncrementalXRef` wrote `"%010d %05d n \r\n"` — 21 bytes. Readers index the table by fixed-width offset, so the extra byte shifted every following entry and forced a cross-reference reconstruction (`qpdf --check`: `invalid xref entry`). The non-incremental writer in `pdf/xref.go` was already correct; its doc comment showed the wrong width and has been corrected.
  - `pdf/modifier_extra_test.go`: regression test asserting every appended xref entry line is 20 bytes

### Changed
- `_validation` now resolves again: `github.com/hhrutter/lzw` was pinned to `v1.0.4`, a version that no longer exists upstream, and the `go.sum` entry for `github.com/hhrutter/tiff v1.0.4` no longer matched the module. The indirect requirements are realigned with what `pdfcpu v0.9.1` declares (`lzw v1.0.0`, `tiff v1.0.1`); the recorded checksums are verified against `sum.golang.org`.
  - `_validation/validation_test.go`: `TestQPDF_ObjectStreamRoundTrip` converts a generated PDF with `qpdf --object-streams=generate`, then merges and overlays it and validates the result with pdfcpu (skipped when `qpdf` is not installed)

## [1.0.11] - 2026-05-18

### Fixed
- `ResolvedFont.ID` now uses the font registration key instead of the resolved family name, so per-family overrides (e.g. registering a CJK font under a custom key) are honored at render time (#30)
  - `template/fontresolver.go`: the resolver stores the input registration key on `ResolvedFont.ID` so downstream font lookups in the renderer match the registered font, not the resolved family fallback
  - `template/fontresolver_test.go`: regression coverage for registration-key vs family-name ID
  - Golden refresh: `_examples/testdata/golden/32_cjk_text.pdf` and `32d_cjk_mixed.pdf` regenerated to reflect the corrected font ID embedded in the content stream

## [1.0.10] - 2026-05-07

### Added
- Per-column horizontal text alignment for tables (#26)
  - Builder: `template.ColumnAlign(aligns ...document.TextAlign)` — sets the horizontal alignment for each column in both the header and body. Columns without a provided alignment fall back to the default left alignment.
  - JSON / GoTemplate schema: `table.columnAlign: ["left", "center", "right"]`
- Example tests: `_examples/{builder,json,gotemplate}/38_table_column_align_test.go` with shared golden

## [1.0.9] - 2026-05-06

### Fixed
- AutoRow/Row no longer splits across page boundaries — a row that does not fit in the remaining space on the current page now moves as a whole to the next page, instead of placing the columns that fit on the current page and re-rendering the full row on the next (#24)
  - `template/grid.go`: `RowBuilder.build()` now sets `BreakInside=BreakAvoid` on the horizontal Box so rows are treated as atomic layout units
  - `document/layout/block.go`: `layoutVerticalChild` falls back to a normal split when a `BreakAvoid` child is the first node on a fresh page, preventing an infinite loop of empty pages when a row is taller than a full page

## [1.0.8] - 2026-05-06

### Added
- Padding support on Text elements following the CSS box model (#23)
  - Builder: `template.TextPadding(Edges)`
  - JSON / GoTemplate schema: `text.style.padding` (uniform, e.g. `"10mm"`) and `text.style.paddings` (CSS shorthand `[top, right, bottom, left]`, 1–4 values)
  - Layout engine: `Style.Padding` and `Style.Border` participate in text flow — wrap width shrinks to the inner content area, lines are offset by the top/left inset, and `BgColor` fills the padded box (`document/layout/flow.go`)
- Example tests: `_examples/{builder,json,gotemplate}/36_text_padding_test.go` with shared golden

## [1.0.7] - 2026-04-29

### Added
- Borders and backgrounds for tables, images, and boxes
  - Builder: `Border(opts...)` with `BorderWidth`, `BorderWidths`, `BorderColor`, `BorderLine`; applied via `WithTableBorder`, `WithImageBorder`, `WithBoxBorder`, `WithTextBorder`, plus `WithImageBackground` / table & box background options
  - JSON / GoTemplate schema: `SchemaBorder { width, widths, color, style }`; `image.border` / `image.background`; `table.border` / `table.cellBorder` / `table.borderCollapse` / `table.background`
  - Layout engine support: borders participate in box-model sizing and pagination (`document/layout/{block,engine,paging}.go`)
- Example tests: `_examples/{builder,json,gotemplate}/35_border_test.go` with shared golden

## [1.0.6] - 2026-04-20

### Added
- Minimum display size constraints for images and QR codes — raise layout overflow to the next page when the target box would render below `minWidth` / `minHeight` (#19)
  - Builder: `MinDisplayWidth(v)` / `MinDisplayHeight(v)` options on Image and QR
  - JSON / GoTemplate schema: `image.minWidth` / `image.minHeight` / `qr.minWidth` / `qr.minHeight`
  - Layout engine propagates overflow when the constraint is violated (`document/layout/block.go`)
- Example tests: `_examples/{builder,json,gotemplate}/34_image_min_size_test.go` with shared golden

## [1.0.5] - 2026-04-19

### Fixed
- Text alignment precision for Standard 14 fonts — right/center alignment now lands at the true container edge instead of drifting up to ~17pt for large bold text
  - `template/fontresolver.go`: `MeasureString` and `LineBreak` now use Adobe Core 14 AFM advance widths when no TTF is registered, instead of the `charCount × size × 0.5` approximation
  - `Resolve` now normalizes an empty `FontFamily` to `Helvetica`, matching the PDF renderer's default
  - Metrics (Ascender / Descender / CapHeight) from AFM are returned for Standard 14 fonts — previously hard-coded 0.8 / -0.2 / 0.7 fallback

### Added
- `pdf/font/standard14.go` — Adobe Standard 14 font constants, `IsStandard14`, `Standard14Metrics`, `Standard14Width`, `NewStandard14Font`
- `pdf/font/standard14_data.go` — AFM-derived width tables and metrics for Helvetica / Times / Courier / Symbol / ZapfDingbats families (14 fonts, printable ASCII coverage)
- Tests: `pdf/font/standard14_test.go`, `template/fontresolver_test.go`

## [1.0.4] - 2026-04-07

### Added
- AcroForm flatten support — flatten form fields into static content (#17)

## [1.0.3] - 2026-03-23

### Fixed
- Multi-page table support — tables inside Row/Col now automatically split across pages
  - `layoutHorizontal` propagates child overflow to the paginator
  - Table headers repeat on each continuation page (existing `layoutTable` logic)

## [1.0.2] - 2026-03-23

### Added
- PDF document merging — combine pages from multiple PDFs into one (#11)
  - `pdf.MergePDFs()`: Core merge engine with object reference remapping
  - `gpdf.Merge()`: High-level facade with `Source`, `PageRange`, `WithMergeMetadata()`
  - `pdf.Writer.AddRawPage()`, `PageTreeRef()`: Raw page insertion support
  - Merge examples: basic merge, page range extraction, metadata, merge + overlay, issue #11 scenario

## [1.0.1] - 2026-03-22

### Added
- RFC 3161 timestamping for digital signatures

## [1.0.0] - 2026-03-22

### Added
- Existing PDF overlay — open, read, and modify existing PDFs
  - `pdf.Reader`: PDF parser with XRef table/stream parsing, page tree traversal, object caching
  - `pdf.Modifier`: Incremental Update engine (non-destructive append to existing PDF)
  - `template.ExistingDocument`: High-level API with `Overlay()`, `EachPage()`, `Save()`
  - `gpdf.Open()`: Facade entry point for opening existing PDFs
  - `render.OverlayRenderer`: Content stream capture for overlay rendering
- Overlay examples: text watermark, page numbers, stamps, confidential header, facade usage

## [0.9.0] - 2026-03-05

### Added
- Absolute positioning for placing elements at exact XY coordinates
- `textIndent` and `cellVAlign` support in JSON/GoTemplate schema
- Comprehensive English documentation for gpdf core
- CONTRIBUTING.md, CODE_OF_CONDUCT.md, SECURITY.md
- GitHub Issue templates (bug report, feature request) and Pull Request template
- CHANGELOG.md
- GoDoc enrichment with `doc.go` files, missing comments, and example tests
- Test coverage improved to 92.0%

### Changed
- Moved Benchmark section after Features in all READMEs
- Unified architecture diagrams to English across all README translations
- Reduced cyclomatic complexity of `applySchemaStyle`

### Fixed
- Stabilized golden tests by using version-independent Producer metadata

## [0.8.0] - 2026-03-03

### Added
- Image fit modes (contain, cover, fill, none)
- Image embedding from file paths
- PNG alpha transparency support
- JSON schema and Go template examples for all features

### Changed
- Restructured `_examples/` into `builder/`, `json/`, `gotemplate/`, `component/` subdirectories
- Unified golden files across builder/json/gotemplate into shared directory
- Reduced cyclomatic complexity in `layoutImage` and `parseColor`

## [0.7.0] - 2026-03-02

### Added
- Reusable components (Invoice, Report, Letter templates)
- Fuzz testing for all packages
- PDF output validation with pdfcpu

## [0.6.0] - 2026-03-02

### Added
- Go template integration (`gpdf.FromGoTemplate`)
- JSON schema generation (`gpdf.FromJSON`)

### Fixed
- UTF-8 to WinAnsiEncoding conversion in PDF literal strings

## [0.5.0] - 2026-03-02

### Added
- Layer 1: PDF Primitives (Writer, XRef, Font, Stream, Image)
- Layer 2: Document Model (Node, Box, Style, Layout Engine)
- Layer 3: Template API (Builder, 12-column Grid, Components)
- CJK support (TrueType + CMap + subsetting)
- Tables with headers, column widths, striped rows, vertical alignment
- Headers & Footers with page numbers
- Multiple units (pt, mm, cm, in, em, %)
- Color spaces (RGB, Grayscale, CMYK)
- JPEG/PNG image embedding
- Document metadata (title, author, subject, creator)
- QR code generation with error correction levels
- Barcode generation (Code 128)
- Text decorations (underline, strikethrough, letter spacing, text indent)
- Lists (bulleted and numbered)
- Buildinfo package with version in PDF Producer metadata
- Benchmarks (10-30x faster than alternatives)
- CI/CD with GitHub Actions
- Multi-language READMEs (EN, JA, ZH, KO, ES, PT)

### Fixed
- Reed-Solomon coefficient order in QR code encoder
- binary.Write return value handling for errcheck lint

[Unreleased]: https://github.com/gpdf-dev/gpdf/compare/v1.0.21...HEAD
[1.0.21]: https://github.com/gpdf-dev/gpdf/compare/v1.0.20...v1.0.21
[1.0.20]: https://github.com/gpdf-dev/gpdf/compare/v1.0.19...v1.0.20
[1.0.19]: https://github.com/gpdf-dev/gpdf/compare/v1.0.18...v1.0.19
[1.0.18]: https://github.com/gpdf-dev/gpdf/compare/v1.0.17...v1.0.18
[1.0.17]: https://github.com/gpdf-dev/gpdf/compare/v1.0.16...v1.0.17
[1.0.16]: https://github.com/gpdf-dev/gpdf/compare/v1.0.15...v1.0.16
[1.0.15]: https://github.com/gpdf-dev/gpdf/compare/v1.0.14...v1.0.15
[1.0.14]: https://github.com/gpdf-dev/gpdf/compare/v1.0.13...v1.0.14
[1.0.13]: https://github.com/gpdf-dev/gpdf/compare/v1.0.12...v1.0.13
[1.0.12]: https://github.com/gpdf-dev/gpdf/compare/v1.0.11...v1.0.12
[1.0.11]: https://github.com/gpdf-dev/gpdf/compare/v1.0.10...v1.0.11
[1.0.10]: https://github.com/gpdf-dev/gpdf/compare/v1.0.9...v1.0.10
[1.0.9]: https://github.com/gpdf-dev/gpdf/compare/v1.0.8...v1.0.9
[1.0.8]: https://github.com/gpdf-dev/gpdf/compare/v1.0.7...v1.0.8
[1.0.7]: https://github.com/gpdf-dev/gpdf/compare/v1.0.6...v1.0.7
[1.0.6]: https://github.com/gpdf-dev/gpdf/compare/v1.0.5...v1.0.6
[1.0.5]: https://github.com/gpdf-dev/gpdf/compare/v1.0.4...v1.0.5
[1.0.4]: https://github.com/gpdf-dev/gpdf/compare/v1.0.3...v1.0.4
[1.0.3]: https://github.com/gpdf-dev/gpdf/compare/v1.0.2...v1.0.3
[1.0.2]: https://github.com/gpdf-dev/gpdf/compare/v1.0.1...v1.0.2
[1.0.1]: https://github.com/gpdf-dev/gpdf/compare/v1.0.0...v1.0.1
[1.0.0]: https://github.com/gpdf-dev/gpdf/compare/v0.9.0...v1.0.0
[0.9.0]: https://github.com/gpdf-dev/gpdf/compare/v0.8.0...v0.9.0
[0.8.0]: https://github.com/gpdf-dev/gpdf/compare/v0.5.0...v0.8.0
[0.7.0]: https://github.com/gpdf-dev/gpdf/releases/tag/v0.7.0
[0.6.0]: https://github.com/gpdf-dev/gpdf/releases/tag/v0.6.0
[0.5.0]: https://github.com/gpdf-dev/gpdf/releases/tag/v0.5.0
