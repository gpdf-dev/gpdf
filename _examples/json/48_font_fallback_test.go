package json_test

import (
	"testing"

	"github.com/gpdf-dev/gpdf/_examples/testutil"
	"github.com/gpdf-dev/gpdf/template"
)

func TestJSON_48_FontFallback(t *testing.T) {
	jpData := loadCJKFont(t, "NotoSansJP-Regular.ttf")
	krData := loadCJKFont(t, "NotoSansKR-Regular.ttf")

	schema := []byte(`{
		"page": {"size": "A4", "margins": "20mm"},
		"metadata": {"title": "Font Fallback", "author": "gpdf"},
		"body": [
			{"row": {"cols": [
				{"span": 12, "elements": [
					{"type": "text", "content": "Invoice 請求書", "style": {"size": 20, "bold": true, "color": "#0D47A1"}},
					{"type": "spacer", "height": "5mm"}
				]}
			]}},
			{"row": {"cols": [
				{"span": 6, "elements": [
					{"type": "text", "content": "Customer: 株式会社サンプル"},
					{"type": "text", "content": "Address: 東京都渋谷区神宮前1-2-3"}
				]},
				{"span": 6, "elements": [
					{"type": "text", "content": "Branch: 서울 지점"},
					{"type": "text", "content": "Total: ¥120,000 (税込)"}
				]}
			]}},
			{"row": {"cols": [
				{"span": 12, "elements": [
					{"type": "spacer", "height": "5mm"},
					{"type": "text", "content": "This paragraph mixes English and 日本語, so each line is measured with the font that draws each character: 吾輩は猫である。名前はまだ無い。どこで生れたかとんと見当がつかぬ。"}
				]}
			]}}
		]
	}`)

	doc, err := template.FromJSON(schema, nil,
		template.WithFont("NotoSansJP", jpData),
		template.WithFont("NotoSansKR", krData),
		template.WithFallbackFonts("NotoSansJP", "NotoSansKR"),
	)
	if err != nil {
		t.Fatalf("FromJSON error: %v", err)
	}
	testutil.GeneratePDFSharedGolden(t, "48_font_fallback.pdf", doc)
}
