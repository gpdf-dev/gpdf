// Package gpdf is a pure Go, zero-dependency PDF generation library.
//
// gpdf provides a layered architecture for PDF creation:
//
//   - pdf (Layer 1): Low-level PDF primitives — objects, streams, fonts, images
//   - document (Layer 2): Document model — nodes, box model, layout engine, renderer
//   - template (Layer 3): High-level declarative API — builders, grids, components
//
// Most users should start with the template package for the simplest API:
//
//	doc := gpdf.NewDocument(
//	    gpdf.WithPageSize(document.A4),
//	    gpdf.WithMargins(document.UniformEdges(document.Mm(15))),
//	)
//	page := doc.AddPage()
//	page.AutoRow(func(r *template.RowBuilder) {
//	    r.Col(12, func(c *template.ColBuilder) {
//	        c.Text("Hello, World!", template.FontSize(24))
//	    })
//	})
//	data, err := doc.Generate()
package gpdf

import (
	gotemplate "text/template"

	"github.com/gpdf-dev/gpdf/document"
	"github.com/gpdf-dev/gpdf/encrypt"
	"github.com/gpdf-dev/gpdf/pdf"
	"github.com/gpdf-dev/gpdf/pdf/font"
	"github.com/gpdf-dev/gpdf/pdfa"
	"github.com/gpdf-dev/gpdf/signature"
	"github.com/gpdf-dev/gpdf/template"
)

// NewDocument creates a new PDF document builder with the given options.
// This is the primary entry point for creating PDFs using the high-level API.
func NewDocument(opts ...template.Option) *template.Document {
	return template.New(opts...)
}

// Re-export commonly used option functions for convenience.
var (
	// WithPageSize sets the page dimensions.
	WithPageSize = template.WithPageSize
	// WithMargins sets the page margins.
	WithMargins = template.WithMargins
	// WithFont registers a TrueType font.
	WithFont = template.WithFont
	// WithFallbackFonts lists registered fonts used for characters the
	// requested font has no glyph for.
	WithFallbackFonts = template.WithFallbackFonts
	// WithShaper sets the text shaper used for complex scripts and
	// bidirectional text.
	WithShaper = template.WithShaper
	// WithDefaultFont sets the default font family and size.
	WithDefaultFont = template.WithDefaultFont
	// WithMetadata sets document metadata (title, author, etc.).
	WithMetadata = template.WithMetadata
	// WithWriterSetup registers a Writer configuration hook for extensions.
	WithWriterSetup = template.WithWriterSetup
	// WithBackgroundImage draws an image beneath the content of every page.
	WithBackgroundImage = template.WithBackgroundImage
	// WithBackgroundColor fills every page with a solid color beneath all content.
	WithBackgroundColor = template.WithBackgroundColor
)

// Text shaping types, re-exported from [font] for implementers of a
// shaper. See [WithShaper].
type (
	// Shaper resolves bidirectional levels and shapes text into glyphs.
	Shaper = font.Shaper
	// ShapeRun is a run of text to shape.
	ShapeRun = font.ShapeRun
	// ShapeFace is a font a Shaper shapes with.
	ShapeFace = font.ShapeFace
	// Glyph is one positioned glyph produced by a Shaper.
	Glyph = font.Glyph
	// Direction is a text direction passed to a Shaper.
	Direction = font.Direction
)

// Text directions for a [Shaper], also usable as a paragraph direction
// (see template.Direction).
const (
	DirectionAuto = font.DirectionAuto
	DirectionLTR  = font.DirectionLTR
	DirectionRTL  = font.DirectionRTL
)

// Re-export page sizes for convenience. See [document.A4] and friends
// for exact dimensions, and [document.Size.Landscape] for landscape pages.
var (
	// ISO 216 A series.
	A0  = document.A0
	A1  = document.A1
	A2  = document.A2
	A3  = document.A3
	A4  = document.A4
	A5  = document.A5
	A6  = document.A6
	A7  = document.A7
	A8  = document.A8
	A9  = document.A9
	A10 = document.A10

	// ISO 216 B series.
	B0  = document.B0
	B1  = document.B1
	B2  = document.B2
	B3  = document.B3
	B4  = document.B4
	B5  = document.B5
	B6  = document.B6
	B7  = document.B7
	B8  = document.B8
	B9  = document.B9
	B10 = document.B10

	// ISO 269 C series (envelopes) and DL.
	C0  = document.C0
	C1  = document.C1
	C2  = document.C2
	C3  = document.C3
	C4  = document.C4
	C5  = document.C5
	C6  = document.C6
	C7  = document.C7
	C8  = document.C8
	C9  = document.C9
	C10 = document.C10
	DL  = document.DL

	// US paper sizes.
	Letter = document.Letter
	Legal  = document.Legal
)

// Re-export QR code option functions for convenience.
var (
	// QRSize sets the display size of a QR code (width = height).
	QRSize = template.QRSize
	// QRErrorCorrection sets the QR error correction level.
	QRErrorCorrection = template.QRErrorCorrection
	// QRScale sets the pixels per QR module.
	QRScale = template.QRScale
)

// Re-export barcode option functions for convenience.
var (
	// BarcodeWidth sets the display width of a barcode.
	BarcodeWidth = template.BarcodeWidth
	// BarcodeHeight sets the display height of a barcode.
	BarcodeHeight = template.BarcodeHeight
	// BarcodeFormat sets the barcode symbology.
	BarcodeFormat = template.BarcodeFormat
)

// Re-export absolute positioning option functions for convenience.
var (
	// AbsoluteWidth sets the width constraint for absolute-positioned content.
	AbsoluteWidth = template.AbsoluteWidth
	// AbsoluteHeight sets the height constraint for absolute-positioned content.
	AbsoluteHeight = template.AbsoluteHeight
	// AbsoluteOriginPage sets the coordinate origin to the page corner.
	AbsoluteOriginPage = template.AbsoluteOriginPage
)

// Re-export JSON schema / Go template integration functions.
var (
	// FromJSON creates a Document from a JSON schema definition with
	// optional Go template data binding.
	FromJSON = template.FromJSON
	// FromTemplate creates a Document by executing a pre-parsed Go
	// template that produces JSON schema output.
	FromTemplate = template.FromTemplate
	// TemplateFuncMap returns helper functions (e.g., toJSON) for use
	// when parsing Go templates for FromTemplate.
	TemplateFuncMap = template.TemplateFuncMap
)

// Re-export reusable component constructors for convenience.
var (
	// NewInvoice creates a ready-to-generate invoice PDF from structured data.
	NewInvoice = template.Invoice
	// NewReport creates a ready-to-generate report PDF from structured data.
	NewReport = template.Report
	// NewLetter creates a ready-to-generate business letter PDF from structured data.
	NewLetter = template.Letter
)

// WithPDFA returns a template.Option that enables PDF/A conformance.
func WithPDFA(opts ...pdfa.Option) template.Option {
	return template.WithWriterSetup(func(pw *pdf.Writer) {
		pdfa.Apply(pw, opts...)
	})
}

// WithEncryption returns a template.Option that enables AES-256 encryption.
func WithEncryption(opts ...encrypt.Option) template.Option {
	return template.WithWriterSetup(func(pw *pdf.Writer) {
		_ = encrypt.Apply(pw, opts...)
	})
}

// SignDocument adds a digital signature to a generated PDF.
// This is a post-processing step applied after document generation.
func SignDocument(pdfData []byte, signer signature.Signer, opts ...signature.Option) ([]byte, error) {
	return signature.Sign(pdfData, signer, opts...)
}

// Open creates an ExistingDocument from raw PDF data for reading and modifying.
// Use the returned document's Overlay method to add content on top of existing pages.
//
//	doc, err := gpdf.Open(pdfBytes, gpdf.WithFont("NotoSans", fontData))
//	doc.Overlay(0, func(p *template.PageBuilder) {
//	    p.AutoRow(func(r *template.RowBuilder) {
//	        r.Col(12, func(c *template.ColBuilder) {
//	            c.Text("APPROVED", template.FontSize(48))
//	        })
//	    })
//	})
//	result, err := doc.Save()
func Open(data []byte, opts ...template.Option) (*template.ExistingDocument, error) {
	return template.OpenExisting(data, opts...)
}

// ---------------------------------------------------------------------------
// PDF Merge
// ---------------------------------------------------------------------------

// PageRange specifies a 1-based inclusive range of pages.
// Zero values mean "from start" / "to end".
type PageRange struct {
	From int // 1-based; 0 means first page
	To   int // 1-based; 0 means last page
}

// Source represents one input PDF in a merge operation.
type Source struct {
	Data  []byte    // raw PDF bytes
	Pages PageRange // which pages to include; zero value = all pages
}

// MergeOption configures the merge operation.
type MergeOption func(*mergeConfig)

type mergeConfig struct {
	title    string
	author   string
	producer string
}

// WithMergeMetadata sets the document info on the merged output.
func WithMergeMetadata(title, author, producer string) MergeOption {
	return func(c *mergeConfig) {
		c.title = title
		c.author = author
		c.producer = producer
	}
}

// Merge combines pages from multiple PDF sources into a single PDF.
//
//	merged, err := gpdf.Merge(
//	    []gpdf.Source{
//	        {Data: coverPage},
//	        {Data: generated},
//	        {Data: attachment, Pages: gpdf.PageRange{From: 1, To: 3}},
//	    },
//	    gpdf.WithMergeMetadata("Policy Bundle", "Example Ltd", ""),
//	)
func Merge(sources []Source, opts ...MergeOption) ([]byte, error) {
	cfg := mergeConfig{producer: "gpdf " + Version}
	for _, opt := range opts {
		opt(&cfg)
	}

	pdfSources := make([]pdf.MergeSource, len(sources))
	for i, s := range sources {
		from := s.Pages.From - 1
		if s.Pages.From <= 0 {
			from = 0
		}
		to := s.Pages.To - 1
		if s.Pages.To <= 0 {
			to = -1
		}
		pdfSources[i] = pdf.MergeSource{
			Data:     s.Data,
			FromPage: from,
			ToPage:   to,
		}
	}

	return pdf.MergePDFs(pdfSources, pdf.MergeConfig{
		Info: pdf.DocumentInfo{
			Title:    cfg.title,
			Author:   cfg.author,
			Producer: cfg.producer,
		},
	})
}

// NewDocumentFromJSON is an alias for FromJSON that creates a Document
// from a JSON schema, optionally resolving Go template expressions with data.
func NewDocumentFromJSON(schema []byte, data any, opts ...template.Option) (*template.Document, error) {
	return template.FromJSON(schema, data, opts...)
}

// NewDocumentFromTemplate creates a Document by executing a Go template
// that produces JSON schema output.
func NewDocumentFromTemplate(tmpl *gotemplate.Template, data any, opts ...template.Option) (*template.Document, error) {
	return template.FromTemplate(tmpl, data, opts...)
}
