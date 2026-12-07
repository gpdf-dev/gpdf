package builder_test

import (
	"testing"

	"github.com/gpdf-dev/gpdf/_examples/testutil"
	"github.com/gpdf-dev/gpdf/document"
	"github.com/gpdf-dev/gpdf/pdf"
	"github.com/gpdf-dev/gpdf/template"
)

// Text in Helvetica falls back to registered fonts for the characters
// Helvetica lacks: Japanese to NotoSansJP, Korean to NotoSansKR.
func TestExample_48_FontFallback(t *testing.T) {
	jpData := loadFont(t, "NotoSansJP-Regular.ttf")
	krData := loadFont(t, "NotoSansKR-Regular.ttf")

	doc := template.New(
		template.WithPageSize(document.A4),
		template.WithMargins(document.UniformEdges(document.Mm(20))),
		template.WithFont("NotoSansJP", jpData),
		template.WithFont("NotoSansKR", krData),
		template.WithFallbackFonts("NotoSansJP", "NotoSansKR"),
		template.WithMetadata(document.DocumentMetadata{
			Title:  "Font Fallback",
			Author: "gpdf",
		}),
	)

	page := doc.AddPage()

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("Invoice 請求書", template.FontSize(20), template.Bold(),
				template.TextColor(pdf.RGBHex(0x0D47A1)))
			c.Spacer(document.Mm(5))
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(6, func(c *template.ColBuilder) {
			c.Text("Customer: 株式会社サンプル")
			c.Text("Address: 東京都渋谷区神宮前1-2-3")
		})
		r.Col(6, func(c *template.ColBuilder) {
			c.Text("Branch: 서울 지점")
			c.Text("Total: ¥120,000 (税込)")
		})
	})

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Spacer(document.Mm(5))
			c.Text("This paragraph mixes English and 日本語, so each line is measured with the font that draws each character: 吾輩は猫である。名前はまだ無い。どこで生れたかとんと見当がつかぬ。")
		})
	})

	testutil.GeneratePDFSharedGolden(t, "48_font_fallback.pdf", doc)
}
