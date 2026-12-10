<!-- `go test ./schema -run TestSpec -update` で生成。手で編集しない。schema/spec/ja.md・schema/gpdf.schema.json・schema/examples/ を直すこと。 -->

# gpdf JSON — 文書定義の仕様（正典）

> gpdf の `template.FromJSON` に渡す JSON を書くために必要なものを1ファイルにまとめたもの。本文・JSON Schema・検証済みの実例が入っている。AI に JSON を書かせるときは、このファイルをそのまま渡せばよい。

- 公開場所: `https://gpdf.dev/spec/gpdf-json-spec.ja.md`（英語版 `gpdf-json-spec.en.md`）
- JSON Schema: `https://gpdf.dev/schema/gpdf.schema.json`（付録A と同じもの）
- 生成物。原本は gpdf リポジトリの `schema/` にある

🔴 **ここに載っている JSON はすべて実装に通したもの。** 付録A の Schema は gpdf が読み込む Go の型とテストで突き合わせてあり、付録B の実例はすべて Schema の検証と PDF の生成をテストで通している。

---

## 1. 書いて、確かめて、直す

文書は **JSON ファイル1つ**。手順は4つ。

1. **書く。** 付録B のいちばん近い実例から始める。
2. **Schema で検証する。** 付録A（または上の URL）に対して JSON Schema バリデータを掛ける。知らない欄・不正な色・不正な寸法・範囲外の `span` はここで落ちる。
3. **生成する。** 「7. 生成のしかた」のプログラムで PDF にする。
4. **確かめる。** 「8. 出来上がりの確かめ方」の手順で、文字が化けていないか・要素が消えていないかを見る。

- 🔴 **gpdf 自身は多くの間違いを黙って飲み込む。** 不正な値を持つ要素は捨てられ、エラーにならずに PDF ができる（「6. 黙って飲み込まれるもの」）。だから **手順2 と手順4 を省かないこと。** 生成が成功したことは、意図どおりにできたことを意味しない。
- **欄の名前・型・列挙値・書式の正は付録A。** この本文には写していない。

## 2. 文書の形

最上位は `page`（必須）と、中身を置く欄からなる。

| 欄 | 役割 |
|---|---|
| `page` | 用紙サイズ・向き・余白・全ページ共通の背景 |
| `metadata` | PDF に埋め込むタイトル・作成者など |
| `header` / `footer` | 全ページの上端・下端に繰り返す行 |
| `body` | 本文の行。収まらなければ**自動で改ページ**する |
| `pages` | 明示的に分けたページの配列。各ページが自分の `body` を持つ |
| `absolute` | 座標を指定して置く要素（ハンコ・透かし・欄外の注記など） |

- `body` と `pages` は両方書ける。`body` が1ページ目として先に置かれ、`pages` が後に続く。
- **改ページを自分で決めたいときだけ `pages` を使う。** 長い表や文章は `body` に置けば勝手に次ページへ流れる。

### 行と列（12カラムのグリッド）

本文は **行（`row`）の並び** で、各行は **列（`cols`）** を左から並べる。列の幅は `span` で、**1行の `span` の合計を 12 にする。**

- 🔴 **合計が 12 かどうかは誰も検査しない**（Schema は各 `span` が 1〜12 であることしか見ない）。12 を超えると右端からはみ出し、足りないと右側が空く。
- 空きを作りたいときは、中身の無い列（`{"span": 4, "text": ""}`）を置く。
- 行の高さは既定で中身に合わせて伸びる。`height` を寸法で書くと固定になる。

### 列の中身：省略形と `elements`

列に要素を1つだけ置くなら、列に直接書く（**省略形**）。

```json
{ "span": 12, "text": "見出し", "style": { "size": 18, "bold": true } }
```

複数を縦に積むなら `elements` 配列に `type` 付きで並べる。

```json
{ "span": 12, "elements": [
  { "type": "text", "content": "見出し", "style": { "size": 18, "bold": true } },
  { "type": "spacer", "height": "4mm" },
  { "type": "text", "content": "本文" }
]}
```

- 🔴 **`elements` があると、同じ列の省略形の欄（`text` / `table` など）はすべて無視される。** 混ぜないこと。
- 省略形の `text` に対応する文字列の欄は、`elements` の中では `content` になる。

## 3. 要素

`type` は次の13種。各要素の欄は付録A を見ること。

| `type` | 何を置くか | 省略形 |
|---|---|---|
| `text` | 文章。`style` で大きさ・太字・色・揃え・背景・余白など | `text` + `style` |
| `link` | リンク付きの文章。URL は `style.link` に書く（青・下線が既定） | なし |
| `richText` | 1段落の中で部分ごとに書式を変える（太字の一部・文中リンクなど） | `richText` |
| `image` | PNG / JPEG / SVG。`src` は data URI・ファイルパス・base64・SVG 文字列 | `image` |
| `table` | 見出し行とデータ行の表。長ければページをまたぐ | `table` |
| `list` | 箇条書き（`"ordered"` で番号付き） | `list` |
| `line` | 横線 | `line` |
| `spacer` | 縦の空き（`height` に寸法） | `spacer`（寸法の文字列） |
| `qrcode` | QR コード | `qrcode` |
| `barcode` | バーコード（Code 128） | `barcode` |
| `box` | 背景・枠・角丸・余白を持つ入れ物。中に `elements` を積む。入れ子にできる | `box` |
| `pageNumber` | 現在のページ番号（`header` / `footer` で使う） | なし |
| `totalPages` | 総ページ数 | なし |

- **`header` / `footer` も本文と同じ行と列で書く。** ページ番号は `footer` の列の `elements` に `pageNumber` を置く。
- `pageNumber` と `totalPages` は数字だけを出す。「1 / 3」のような組み立ては、列を分けて隣に並べる。

## 4. 寸法と色

- **寸法は単位付きの文字列。** `mm` / `cm` / `in` / `pt` / `em` / `%`。単位の無い数字は `pt`。正確な書式は付録A の `dimension`。
- **文字の大きさ（`size`）と字間（`letterSpacing`）だけは数値で、単位は pt。**
- **色は文字列。** `#RRGGBB` / `rgb(r, g, b)`（各 0.0〜1.0）/ `gray(v)`（0.0〜1.0）/ 8色の名前。`rgb()` は **0〜255 ではない**ことに注意。
- **`opacity` の 0 は「透明」ではなく「指定なし＝不透明」。** 透かしを薄くしたいなら 0.1〜0.3 のように 0 より大きい値を書く。
- 4辺を個別に書く欄（`paddings` / `margins` / `widths`）は CSS と同じ **上・右・下・左** の順。

## 5. フォント

- **フォントを登録しなければ、PDF 標準のフォント（Helvetica 系）が使われる。** 書けるのは実質 **ASCII だけ**。
- 🔴 **日本語・中国語・韓国語は、フォントを登録しないと `?` になる。** エラーにはならない。`—`（全角ダッシュ）のような ASCII 外の記号も、標準フォントでは消えたり別の字に化けたりする。
- **フォントの登録は JSON ではなく生成側（Go）の仕事。** JSON の `fontFamily` は「登録済みの名前を選ぶ」ことしかできず、登録されていない名前を書くと**黙って既定のフォントに戻る**。
- 🔴 **表のセルには `fontFamily` を指定する欄が無く、既定のフォントで描かれる。** だから CJK を含む文書は、**フォントを既定のフォントとして登録する**（「7. 生成のしかた」）。そうすれば JSON に `fontFamily` を1つも書かなくてよい。
- `bold` / `italic` は、その書体のファイルが登録されていなければ通常の書体で描かれる。

## 6. 黙って飲み込まれるもの

gpdf は次のものを **エラーにせず、捨てるか既定値に戻して PDF を作る。** 手順2（Schema）で落ちるものと、手順4（確かめ）でしか分からないものがある。

| 書いたもの | gpdf の振る舞い | どこで気づけるか |
|---|---|---|
| 知らない欄（綴り間違い・存在しない機能） | 無視 | Schema |
| 要素の不正な色（`"#ggg"`、`"rgb(255,0,0)"` など） | その色指定だけ無視 | Schema |
| 不正な寸法の `row.height` | **その行ごと消える** | Schema |
| 不正な寸法の `spacer` | 空きが消える | Schema |
| 知らない `type` | その要素が消える | Schema |
| `elements` と省略形の併記 | 省略形が消える | 生成後に目で見る |
| 読めない画像（パスの誤り・壊れた base64） | **その画像が消える** | 生成後に目で見る |
| `span` の合計が 12 でない | はみ出す・空く | 生成後に目で見る |
| 登録していない `fontFamily` | 既定のフォントに戻る | 生成後に目で見る |
| 標準フォントで ASCII 以外の文字 | `?` になる・消える | `pdftotext` |
| 表の `headerStyle` の `bold` / `size` / `fontFamily` | **無視**（効くのは `color` と `background` だけ） | 生成後に目で見る |
| `type: "link"` で `style.link` が無い | ただの文章になる | 生成後に目で見る |

**エラーになるのは** JSON の構文エラー、未知の用紙サイズ、`page.margins` の不正な寸法、全ページ背景（`page.background`）の不正な色・画像くらい。

## 7. 生成のしかた

`template.FromJSON` に JSON を渡して `Generate` する。次のプログラムはそのまま使える。第3引数にフォントファイルを渡すと、それを既定のフォントとして登録する。

```go
// render: go run . <in.json> <out.pdf> [font.ttf]
package main

import (
	"log"
	"os"

	"github.com/gpdf-dev/gpdf/template"
)

func main() {
	if len(os.Args) < 3 {
		log.Fatal("usage: render <in.json> <out.pdf> [font.ttf]")
	}
	src, err := os.ReadFile(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	var opts []template.Option
	if len(os.Args) > 3 { // CJK etc.: register the font and make it the default
		font, err := os.ReadFile(os.Args[3])
		if err != nil {
			log.Fatal(err)
		}
		opts = append(opts,
			template.WithFont("Main", font),
			template.WithDefaultFont("Main", 10))
	}
	doc, err := template.FromJSON(src, nil, opts...)
	if err != nil {
		log.Fatal(err)
	}
	pdf, err := doc.Generate()
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(os.Args[2], pdf, 0o644); err != nil {
		log.Fatal(err)
	}
}
```

```sh
go mod init render && go get github.com/gpdf-dev/gpdf
go run . invoice.json invoice.pdf                       # 英数字だけの文書
go run . quote.json quote.pdf NotoSansJP-Regular.ttf    # 日本語を含む文書
```

- **画像のファイルパスは、プログラムを実行した場所からの相対パス。** 迷うなら data URI で JSON に埋め込む。
- `FromJSON` の第2引数にデータを渡すと、JSON は **Go テンプレート** として先に展開される（`{{.Name}}` など）。AI が書いた JSON を直接生成するときは `nil` を渡す。

## 8. 出来上がりの確かめ方

**生成が成功しても、意図どおりとは限らない**（「6. 黙って飲み込まれるもの」）。PDF ができたら次を見る。

1. **文字が出ているか。** `pdftotext out.pdf -` で文字を抜き出し、**`?` が並んでいないか**、書いた文章が全部あるかを見る。フォントの登録漏れはここで分かる。
2. **ページ数が想定どおりか。** `pdfinfo out.pdf` の `Pages`。1ページのつもりが2ページなら、何かがはみ出して改ページしている。
3. **見た目。** PDF を読めるなら PDF を、読めないなら `pdftoppm -png -r 60 out.pdf page` で画像にして見る。消えた画像・はみ出した列・効いていない見出しの書式はここでしか分からない。

AI に書かせる場合、**AI 自身がこの3つを実行して直せる。** 生成と確認を AI の手に渡しておけば、人が見るのは最後の1回で済む。

---

## 付録A. JSON Schema

欄の名前・型・列挙値・書式の正はここだけ。本文には写していない。

#### `gpdf.schema.json`

```json
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "$id": "https://gpdf.dev/schema/gpdf.schema.json",
  "title": "gpdf Document Schema",
  "description": "JSON schema for gpdf PDF generation library. Defines the declarative document format accepted by template.FromJSON().",
  "type": "object",
  "required": ["page"],
  "additionalProperties": false,
  "properties": {
    "page": {
      "$ref": "#/$defs/page",
      "description": "Page-level settings (size, margins)."
    },
    "metadata": {
      "$ref": "#/$defs/metadata",
      "description": "Optional document metadata (title, author, etc.)."
    },
    "header": {
      "type": "array",
      "description": "Rows rendered at the top of every page.",
      "items": { "$ref": "#/$defs/row" }
    },
    "footer": {
      "type": "array",
      "description": "Rows rendered at the bottom of every page.",
      "items": { "$ref": "#/$defs/row" }
    },
    "body": {
      "type": "array",
      "description": "Main content rows. Automatically paginated.",
      "items": { "$ref": "#/$defs/row" }
    },
    "pages": {
      "type": "array",
      "description": "Explicit page definitions. Each entry becomes one page with its own body and absolute elements.",
      "items": { "$ref": "#/$defs/pageBody" }
    },
    "absolute": {
      "type": "array",
      "description": "Absolute-positioned elements on the first page (or all pages when used with body).",
      "items": { "$ref": "#/$defs/absolute" }
    }
  },
  "$defs": {
    "dimension": {
      "type": "string",
      "description": "A dimension value with unit. Supported units: mm, cm, in, pt, em, %. A bare number defaults to pt. 'auto' is also accepted.",
      "pattern": "^(auto|[0-9]+(\\.[0-9]+)?(mm|cm|in|pt|em|%)|[0-9]+(\\.[0-9]+)?)$"
    },
    "color": {
      "type": "string",
      "description": "A color value. Supported formats: named colors (red, blue, ...), hex (#RRGGBB), rgb(r, g, b) with 0.0-1.0 floats, or gray(v) with 0.0-1.0.",
      "anyOf": [
        {
          "enum": ["black", "white", "red", "green", "blue", "yellow", "cyan", "magenta"]
        },
        {
          "pattern": "^#[0-9A-Fa-f]{6}$"
        },
        {
          "pattern": "^rgb\\(\\s*[0-9]*\\.?[0-9]+\\s*,\\s*[0-9]*\\.?[0-9]+\\s*,\\s*[0-9]*\\.?[0-9]+\\s*\\)$"
        },
        {
          "pattern": "^gray\\(\\s*[0-9]*\\.?[0-9]+\\s*\\)$"
        }
      ]
    },
    "page": {
      "type": "object",
      "description": "Page-level settings.",
      "required": ["size"],
      "additionalProperties": false,
      "properties": {
        "size": {
          "type": "string",
          "description": "Page size (ISO 216 A/B series, ISO 269 C series and DL, or US Letter/Legal). Case-insensitive.",
          "enum": ["A0", "A1", "A2", "A3", "A4", "A5", "A6", "A7", "A8", "A9", "A10", "B0", "B1", "B2", "B3", "B4", "B5", "B6", "B7", "B8", "B9", "B10", "C0", "C1", "C2", "C3", "C4", "C5", "C6", "C7", "C8", "C9", "C10", "DL", "Letter", "Legal"]
        },
        "orientation": {
          "type": "string",
          "description": "Page orientation. \"landscape\" swaps width and height of the page size.",
          "enum": ["portrait", "landscape"]
        },
        "margins": {
          "$ref": "#/$defs/dimension",
          "description": "Uniform page margins (e.g. \"20mm\", \"15pt\")."
        },
        "background": {
          "$ref": "#/$defs/background",
          "description": "Background drawn beneath the content of every page."
        }
      }
    },
    "background": {
      "type": "object",
      "description": "Full-page background: an optional solid color with an optional image on top. Ignores page margins.",
      "additionalProperties": false,
      "properties": {
        "color": {
          "$ref": "#/$defs/color",
          "description": "Solid fill color for the whole page."
        },
        "image": {
          "type": "string",
          "description": "Background image source: data URI, file path, or raw base64 string."
        },
        "fit": {
          "type": "string",
          "description": "How the image is scaled to the page (centered). Default \"cover\".",
          "enum": ["cover", "contain", "stretch", "original"]
        },
        "opacity": {
          "type": "number",
          "minimum": 0,
          "maximum": 1,
          "description": "Opacity of the background (0.0 transparent – 1.0 opaque). 0 or omitted means fully opaque."
        }
      }
    },
    "metadata": {
      "type": "object",
      "description": "Document metadata embedded in the PDF.",
      "additionalProperties": false,
      "properties": {
        "title": {
          "type": "string",
          "description": "Document title."
        },
        "author": {
          "type": "string",
          "description": "Document author."
        },
        "subject": {
          "type": "string",
          "description": "Document subject."
        },
        "creator": {
          "type": "string",
          "description": "Creator application name."
        }
      }
    },
    "row": {
      "type": "object",
      "description": "A row wrapper containing a row definition.",
      "required": ["row"],
      "additionalProperties": false,
      "properties": {
        "row": {
          "$ref": "#/$defs/rowDef"
        }
      }
    },
    "rowDef": {
      "type": "object",
      "description": "Row definition with height and columns.",
      "required": ["cols"],
      "additionalProperties": false,
      "properties": {
        "height": {
          "type": "string",
          "description": "Row height. Use \"auto\" for automatic height or a dimension (e.g. \"12mm\")."
        },
        "cols": {
          "type": "array",
          "description": "Columns in this row. Uses a 12-column grid system.",
          "items": { "$ref": "#/$defs/col" }
        }
      }
    },
    "col": {
      "type": "object",
      "description": "A grid column. Specify content via shorthand fields (text, image, etc.) or the elements array for multiple elements.",
      "required": ["span"],
      "additionalProperties": false,
      "properties": {
        "span": {
          "type": "integer",
          "description": "Column span in the 12-column grid (1-12).",
          "minimum": 1,
          "maximum": 12
        },
        "text": {
          "type": "string",
          "description": "Shorthand: text content for this column."
        },
        "image": {
          "$ref": "#/$defs/image",
          "description": "Shorthand: image element."
        },
        "table": {
          "$ref": "#/$defs/table",
          "description": "Shorthand: table element."
        },
        "list": {
          "$ref": "#/$defs/list",
          "description": "Shorthand: list element."
        },
        "line": {
          "$ref": "#/$defs/line",
          "description": "Shorthand: horizontal line element."
        },
        "spacer": {
          "$ref": "#/$defs/dimension",
          "description": "Shorthand: vertical spacer with the given height."
        },
        "qrcode": {
          "$ref": "#/$defs/qrcode",
          "description": "Shorthand: QR code element."
        },
        "barcode": {
          "$ref": "#/$defs/barcode",
          "description": "Shorthand: barcode element."
        },
        "richText": {
          "$ref": "#/$defs/richText",
          "description": "Shorthand: rich text paragraph with mixed inline styles."
        },
        "box": {
          "$ref": "#/$defs/box",
          "description": "Shorthand: styled container with nested elements."
        },
        "style": {
          "$ref": "#/$defs/style",
          "description": "Text style applied to the text shorthand field."
        },
        "elements": {
          "type": "array",
          "description": "Multiple elements in this column. Use instead of shorthand fields when a column needs more than one element.",
          "items": { "$ref": "#/$defs/element" }
        }
      }
    },
    "element": {
      "type": "object",
      "description": "A content element within a column or absolute container.",
      "required": ["type"],
      "additionalProperties": false,
      "properties": {
        "type": {
          "type": "string",
          "description": "Element type.",
          "enum": ["text", "link", "richText", "image", "table", "list", "line", "spacer", "qrcode", "barcode", "box", "pageNumber", "totalPages"]
        },
        "content": {
          "type": "string",
          "description": "Text content (for type \"text\" or \"link\"; a link takes its URI from style.link)."
        },
        "style": {
          "$ref": "#/$defs/style",
          "description": "Text styling properties."
        },
        "image": {
          "$ref": "#/$defs/image",
          "description": "Image configuration (for type \"image\")."
        },
        "table": {
          "$ref": "#/$defs/table",
          "description": "Table configuration (for type \"table\")."
        },
        "list": {
          "$ref": "#/$defs/list",
          "description": "List configuration (for type \"list\")."
        },
        "line": {
          "$ref": "#/$defs/line",
          "description": "Line configuration (for type \"line\")."
        },
        "height": {
          "$ref": "#/$defs/dimension",
          "description": "Height for spacer elements."
        },
        "qrcode": {
          "$ref": "#/$defs/qrcode",
          "description": "QR code configuration (for type \"qrcode\")."
        },
        "barcode": {
          "$ref": "#/$defs/barcode",
          "description": "Barcode configuration (for type \"barcode\")."
        },
        "richText": {
          "$ref": "#/$defs/richText",
          "description": "Rich text configuration (for type \"richText\")."
        },
        "box": {
          "$ref": "#/$defs/box",
          "description": "Box configuration (for type \"box\")."
        }
      }
    },
    "style": {
      "type": "object",
      "description": "Text styling properties.",
      "additionalProperties": false,
      "properties": {
        "size": {
          "type": "number",
          "description": "Font size in points.",
          "exclusiveMinimum": 0
        },
        "bold": {
          "type": "boolean",
          "description": "Bold text."
        },
        "italic": {
          "type": "boolean",
          "description": "Italic text."
        },
        "align": {
          "type": "string",
          "description": "Text alignment.",
          "enum": ["left", "center", "right"]
        },
        "color": {
          "$ref": "#/$defs/color",
          "description": "Text color."
        },
        "background": {
          "$ref": "#/$defs/color",
          "description": "Background color."
        },
        "fontFamily": {
          "type": "string",
          "description": "Font family name (e.g. \"Helvetica\", \"Courier\", \"Times-Roman\", or a registered TrueType font)."
        },
        "underline": {
          "type": "boolean",
          "description": "Underlined text."
        },
        "strikethrough": {
          "type": "boolean",
          "description": "Strikethrough text."
        },
        "letterSpacing": {
          "type": "number",
          "description": "Additional letter spacing in points."
        },
        "direction": {
          "type": "string",
          "enum": ["auto", "ltr", "rtl"],
          "description": "Base direction of the paragraph. Takes effect only when the program sets a text shaper (template.WithShaper); otherwise ignored. Default \"auto\": from the first strong character. Does not change alignment: set \"align\": \"right\" for right-to-left text."
        },
        "textIndent": {
          "$ref": "#/$defs/dimension",
          "description": "First-line text indent (e.g. \"24pt\", \"10mm\")."
        },
        "padding": {
          "$ref": "#/$defs/dimension",
          "description": "Uniform padding inside the text element (e.g. \"10mm\"). The padded area is part of the element height and is filled by background."
        },
        "paddings": {
          "type": "array",
          "items": { "$ref": "#/$defs/dimension" },
          "minItems": 1,
          "maxItems": 4,
          "description": "Per-edge padding in CSS order [top, right, bottom, left]. Overrides padding."
        },
        "borderRadius": {
          "$ref": "#/$defs/dimension",
          "description": "Rounds the corners of the text background and uniform border."
        },
        "opacity": {
          "type": "number",
          "minimum": 0,
          "maximum": 1,
          "description": "Opacity of the text (0.0 transparent – 1.0 opaque). 0 or omitted means fully opaque."
        },
        "link": {
          "type": "string",
          "description": "URI the text links to (e.g. \"https://gpdf.dev\")."
        }
      }
    },
    "richText": {
      "type": "object",
      "description": "Paragraph composed of inline fragments with individual styles. The block style is the base style of every fragment.",
      "required": ["fragments"],
      "additionalProperties": false,
      "properties": {
        "style": {
          "$ref": "#/$defs/style",
          "description": "Paragraph-level style (alignment etc.), also used as the base style of each fragment."
        },
        "fragments": {
          "type": "array",
          "description": "Inline text spans in order.",
          "items": {
            "type": "object",
            "required": ["text"],
            "additionalProperties": false,
            "properties": {
              "text": {
                "type": "string",
                "description": "Fragment text. Go template expressions are supported via FromTemplate."
              },
              "style": {
                "$ref": "#/$defs/style",
                "description": "Style overrides for this fragment."
              }
            }
          }
        }
      }
    },
    "image": {
      "type": "object",
      "description": "Image element. Supports base64, data URIs, and file paths.",
      "required": ["src"],
      "additionalProperties": false,
      "properties": {
        "src": {
          "type": "string",
          "description": "Image source (PNG, JPEG or SVG): data URI (data:image/png;base64,... or data:image/svg+xml;utf8,...), file path, raw base64 string, or inline SVG markup."
        },
        "width": {
          "$ref": "#/$defs/dimension",
          "description": "Image width constraint."
        },
        "height": {
          "$ref": "#/$defs/dimension",
          "description": "Image height constraint."
        },
        "fit": {
          "type": "string",
          "description": "Image fit mode within the available space.",
          "enum": ["contain", "cover", "stretch", "original"]
        },
        "align": {
          "type": "string",
          "description": "Horizontal alignment of the image.",
          "enum": ["left", "center", "right"]
        },
        "minWidth": {
          "$ref": "#/$defs/dimension",
          "description": "Minimum display width. When the remaining space is narrower, the image moves to the next page instead of shrinking."
        },
        "minHeight": {
          "$ref": "#/$defs/dimension",
          "description": "Minimum display height. When the remaining space is shorter, the image moves to the next page instead of shrinking."
        },
        "border": {
          "$ref": "#/$defs/border",
          "description": "Border around the image."
        },
        "background": {
          "$ref": "#/$defs/color",
          "description": "Color drawn behind the image (visible around a \"contain\" fit or through transparency)."
        },
        "borderRadius": {
          "$ref": "#/$defs/dimension",
          "description": "Clips the image to rounded corners of this radius."
        },
        "opacity": {
          "type": "number",
          "minimum": 0,
          "maximum": 1,
          "description": "Opacity of the image (0.0 transparent – 1.0 opaque). 0 or omitted means fully opaque."
        },
        "link": {
          "type": "string",
          "description": "URI the image links to (e.g. \"https://gpdf.dev\")."
        }
      }
    },
    "table": {
      "type": "object",
      "description": "Table element with header and data rows.",
      "required": ["header", "rows"],
      "additionalProperties": false,
      "properties": {
        "header": {
          "type": "array",
          "description": "Header row cell texts.",
          "items": { "type": "string" }
        },
        "rows": {
          "type": "array",
          "description": "Data rows. Each row is an array of cell text strings.",
          "items": {
            "type": "array",
            "items": { "type": "string" }
          }
        },
        "columnWidths": {
          "type": "array",
          "description": "Relative column widths as percentages (e.g. [35, 35, 30]).",
          "items": { "type": "number" }
        },
        "headerStyle": {
          "$ref": "#/$defs/style",
          "description": "Styling for the header row."
        },
        "stripeColor": {
          "$ref": "#/$defs/color",
          "description": "Alternating row background color."
        },
        "cellVAlign": {
          "type": "string",
          "description": "Vertical alignment of cell content.",
          "enum": ["top", "middle", "bottom"]
        },
        "columnAlign": {
          "type": "array",
          "description": "Per-column horizontal alignment, in column order.",
          "items": { "type": "string", "enum": ["left", "center", "right"] }
        },
        "border": {
          "$ref": "#/$defs/border",
          "description": "Outer frame around the whole table."
        },
        "cellBorder": {
          "$ref": "#/$defs/border",
          "description": "Border drawn around every header and body cell (a uniform grid)."
        },
        "borderCollapse": {
          "type": "boolean",
          "description": "Merge adjacent cell borders into a single line (like CSS border-collapse: collapse). Default false (separated)."
        },
        "background": {
          "$ref": "#/$defs/color",
          "description": "Fill color of the table's outer box."
        }
      }
    },
    "list": {
      "type": "object",
      "description": "List element (ordered or unordered).",
      "required": ["items"],
      "additionalProperties": false,
      "properties": {
        "type": {
          "type": "string",
          "description": "List type. Defaults to \"unordered\" (bullets).",
          "enum": ["ordered", "unordered"]
        },
        "items": {
          "type": "array",
          "description": "List item texts.",
          "items": { "type": "string" }
        }
      }
    },
    "line": {
      "type": "object",
      "description": "Horizontal line (rule) element.",
      "additionalProperties": false,
      "properties": {
        "color": {
          "$ref": "#/$defs/color",
          "description": "Line color."
        },
        "thickness": {
          "$ref": "#/$defs/dimension",
          "description": "Line thickness (e.g. \"1pt\", \"0.5mm\")."
        }
      }
    },
    "qrcode": {
      "type": "object",
      "description": "QR code element.",
      "required": ["data"],
      "additionalProperties": false,
      "properties": {
        "data": {
          "type": "string",
          "description": "Data to encode in the QR code."
        },
        "size": {
          "$ref": "#/$defs/dimension",
          "description": "QR code size (width and height)."
        },
        "minSize": {
          "$ref": "#/$defs/dimension",
          "description": "Minimum display size. If the layout would shrink the QR code below this value it overflows to the next page instead."
        },
        "errorCorrection": {
          "type": "string",
          "description": "Error correction level. L=~7%, M=~15% (default), Q=~25%, H=~30%.",
          "enum": ["L", "M", "Q", "H"]
        }
      }
    },
    "barcode": {
      "type": "object",
      "description": "Barcode element.",
      "required": ["data"],
      "additionalProperties": false,
      "properties": {
        "data": {
          "type": "string",
          "description": "Data to encode in the barcode."
        },
        "width": {
          "$ref": "#/$defs/dimension",
          "description": "Barcode width."
        },
        "height": {
          "$ref": "#/$defs/dimension",
          "description": "Barcode height."
        },
        "format": {
          "type": "string",
          "description": "Barcode format.",
          "enum": ["code128"]
        }
      }
    },
    "border": {
      "type": "object",
      "description": "Border specification.",
      "additionalProperties": false,
      "properties": {
        "width": {
          "$ref": "#/$defs/dimension",
          "description": "Uniform border width."
        },
        "widths": {
          "type": "array",
          "items": { "$ref": "#/$defs/dimension" },
          "minItems": 4,
          "maxItems": 4,
          "description": "Per-edge widths in CSS order [top, right, bottom, left]."
        },
        "color": {
          "$ref": "#/$defs/color",
          "description": "Border color."
        },
        "style": {
          "type": "string",
          "enum": ["solid", "dashed", "dotted", "none"],
          "description": "Border line style."
        }
      }
    },
    "box": {
      "type": "object",
      "description": "Styled container that stacks its elements vertically. Boxes can be nested.",
      "additionalProperties": false,
      "properties": {
        "width": {
          "$ref": "#/$defs/dimension",
          "description": "Explicit box width."
        },
        "height": {
          "$ref": "#/$defs/dimension",
          "description": "Explicit box height."
        },
        "padding": {
          "$ref": "#/$defs/dimension",
          "description": "Uniform inner padding."
        },
        "paddings": {
          "type": "array",
          "items": { "$ref": "#/$defs/dimension" },
          "minItems": 1,
          "maxItems": 4,
          "description": "Per-edge padding in CSS order [top, right, bottom, left]. Overrides padding."
        },
        "margin": {
          "$ref": "#/$defs/dimension",
          "description": "Uniform outer margin."
        },
        "margins": {
          "type": "array",
          "items": { "$ref": "#/$defs/dimension" },
          "minItems": 1,
          "maxItems": 4,
          "description": "Per-edge margin in CSS order [top, right, bottom, left]. Overrides margin."
        },
        "background": {
          "$ref": "#/$defs/color",
          "description": "Background fill color."
        },
        "border": {
          "$ref": "#/$defs/border",
          "description": "Border around the box."
        },
        "elements": {
          "type": "array",
          "description": "Elements placed inside the box.",
          "items": { "$ref": "#/$defs/element" }
        },
        "borderRadius": {
          "$ref": "#/$defs/dimension",
          "description": "Rounds the corners of the box background and uniform border."
        },
        "opacity": {
          "type": "number",
          "minimum": 0,
          "maximum": 1,
          "description": "Opacity of the box and its content (0.0 transparent – 1.0 opaque). 0 or omitted means fully opaque."
        },
        "link": {
          "type": "string",
          "description": "URI the box and its content links to (e.g. \"https://gpdf.dev\")."
        }
      }
    },
    "absolute": {
      "type": "object",
      "description": "Absolute-positioned container placed at fixed XY coordinates on the page.",
      "required": ["x", "y", "elements"],
      "additionalProperties": false,
      "properties": {
        "x": {
          "$ref": "#/$defs/dimension",
          "description": "X coordinate from the left edge."
        },
        "y": {
          "$ref": "#/$defs/dimension",
          "description": "Y coordinate from the top edge."
        },
        "width": {
          "$ref": "#/$defs/dimension",
          "description": "Width constraint for the container."
        },
        "height": {
          "$ref": "#/$defs/dimension",
          "description": "Height constraint for the container."
        },
        "origin": {
          "type": "string",
          "description": "Coordinate origin. \"content\" = relative to content area (inside margins). \"page\" = relative to page corner.",
          "enum": ["content", "page"],
          "default": "content"
        },
        "elements": {
          "type": "array",
          "description": "Elements to render at this position.",
          "items": { "$ref": "#/$defs/element" }
        }
      }
    },
    "pageBody": {
      "type": "object",
      "description": "Content definition for a single explicit page.",
      "required": ["body"],
      "additionalProperties": false,
      "properties": {
        "body": {
          "type": "array",
          "description": "Rows for this page.",
          "items": { "$ref": "#/$defs/row" }
        },
        "absolute": {
          "type": "array",
          "description": "Absolute-positioned elements for this page.",
          "items": { "$ref": "#/$defs/absolute" }
        }
      }
    }
  }
}
```

## 付録B. 実例

以下の実例はすべて、gpdf のテストで付録A の検証と `template.FromJSON` による生成を通している。いちばん近いものから書き始めること。

#### `01_hello.json`

```json
{
  "page": { "size": "A4", "margins": "20mm" },
  "body": [
    { "row": { "cols": [
      { "span": 12, "text": "Hello, World!", "style": { "size": 24, "bold": true } }
    ]}}
  ]
}
```

#### `02_invoice.json`

```json
{
  "page": { "size": "A4", "margins": "18mm" },
  "metadata": { "title": "Invoice INV-2026-0042", "author": "ACME Corp" },
  "header": [
    { "row": { "cols": [
      { "span": 6, "text": "ACME Corp", "style": { "size": 16, "bold": true, "color": "#1A237E" } },
      { "span": 6, "text": "INVOICE", "style": { "size": 16, "bold": true, "align": "right", "color": "gray(0.4)" } }
    ]}},
    { "row": { "cols": [
      { "span": 12, "elements": [
        { "type": "spacer", "height": "3mm" },
        { "type": "line", "line": { "color": "#1A237E", "thickness": "1pt" } },
        { "type": "spacer", "height": "6mm" }
      ]}
    ]}}
  ],
  "footer": [
    { "row": { "cols": [
      { "span": 8, "text": "Payment due within 30 days. Thank you for your business.", "style": { "size": 8, "color": "gray(0.5)" } },
      { "span": 4, "elements": [
        { "type": "pageNumber", "style": { "size": 8, "align": "right", "color": "gray(0.5)" } }
      ]}
    ]}}
  ],
  "body": [
    { "row": { "cols": [
      { "span": 6, "elements": [
        { "type": "text", "content": "Bill to", "style": { "size": 9, "color": "gray(0.5)" } },
        { "type": "text", "content": "Globex Inc.", "style": { "bold": true } },
        { "type": "text", "content": "123 Market Street" },
        { "type": "text", "content": "San Francisco, CA 94103" }
      ]},
      { "span": 6, "elements": [
        { "type": "text", "content": "Invoice no.  INV-2026-0042", "style": { "align": "right" } },
        { "type": "text", "content": "Issued  2026-11-09", "style": { "align": "right" } },
        { "type": "text", "content": "Due  2026-12-09", "style": { "align": "right" } }
      ]}
    ]}},
    { "row": { "cols": [ { "span": 12, "spacer": "8mm" } ]}},
    { "row": { "cols": [
      { "span": 12, "table": {
        "header": ["Description", "Qty", "Unit price", "Amount"],
        "rows": [
          ["PDF generation - Pro plan (monthly)", "1", "$49.00", "$49.00"],
          ["Additional documents (per 1,000)", "12", "$2.00", "$24.00"],
          ["Priority support", "1", "$15.00", "$15.00"]
        ],
        "columnWidths": [52, 12, 18, 18],
        "columnAlign": ["left", "right", "right", "right"],
        "headerStyle": { "color": "white", "background": "#1A237E" },
        "stripeColor": "#F3F4F8",
        "cellBorder": { "width": "0.5pt", "color": "gray(0.8)" },
        "borderCollapse": true
      }}
    ]}},
    { "row": { "cols": [ { "span": 12, "spacer": "4mm" } ]}},
    { "row": { "cols": [
      { "span": 8, "qrcode": { "data": "https://example.com/pay/INV-2026-0042", "size": "24mm" } },
      { "span": 4, "elements": [
        { "type": "text", "content": "Subtotal   $88.00", "style": { "align": "right" } },
        { "type": "text", "content": "Tax (10%)   $8.80", "style": { "align": "right" } },
        { "type": "spacer", "height": "2mm" },
        { "type": "text", "content": "Total   $96.80", "style": { "align": "right", "bold": true, "size": 14, "color": "#1A237E" } }
      ]}
    ]}}
  ]
}
```

#### `03_report.json`

```json
{
  "page": { "size": "A4", "margins": "20mm" },
  "metadata": { "title": "Quarterly Report Q3 2026", "author": "ACME Corp" },
  "footer": [
    { "row": { "cols": [
      { "span": 10, "text": "ACME Corp - Confidential", "style": { "size": 8, "color": "gray(0.5)" } },
      { "span": 2, "elements": [
        { "type": "pageNumber", "style": { "size": 8, "align": "right", "color": "gray(0.5)" } }
      ]}
    ]}}
  ],
  "pages": [
    { "body": [
      { "row": { "cols": [
        { "span": 12, "elements": [
          { "type": "text", "content": "Quarterly Report", "style": { "size": 28, "bold": true, "color": "#0D47A1" } },
          { "type": "text", "content": "Q3 2026 | Prepared by the Finance team", "style": { "size": 12, "color": "gray(0.4)" } },
          { "type": "spacer", "height": "8mm" }
        ]}
      ]}},
      { "row": { "cols": [
        { "span": 4, "box": {
          "padding": "4mm", "background": "#E3F2FD", "borderRadius": "4pt",
          "elements": [
            { "type": "text", "content": "Revenue", "style": { "size": 9, "color": "gray(0.4)" } },
            { "type": "text", "content": "$1.24M", "style": { "size": 20, "bold": true } }
          ]
        }},
        { "span": 4, "box": {
          "padding": "4mm", "background": "#E8F5E9", "borderRadius": "4pt",
          "elements": [
            { "type": "text", "content": "Customers", "style": { "size": 9, "color": "gray(0.4)" } },
            { "type": "text", "content": "8,512", "style": { "size": 20, "bold": true } }
          ]
        }},
        { "span": 4, "box": {
          "padding": "4mm", "background": "#FFF3E0", "borderRadius": "4pt",
          "elements": [
            { "type": "text", "content": "Churn", "style": { "size": 9, "color": "gray(0.4)" } },
            { "type": "text", "content": "1.8%", "style": { "size": 20, "bold": true } }
          ]
        }}
      ]}},
      { "row": { "cols": [ { "span": 12, "spacer": "8mm" } ]}},
      { "row": { "cols": [
        { "span": 12, "richText": {
          "fragments": [
            { "text": "Revenue grew " },
            { "text": "18% quarter over quarter", "style": { "bold": true, "color": "#1B5E20" } },
            { "text": ", driven by the self-serve plan. See the " },
            { "text": "pricing page", "style": { "underline": true, "color": "#0D47A1", "link": "https://example.com/pricing" } },
            { "text": " for the plan changes that shipped in July." }
          ]
        }}
      ]}},
      { "row": { "cols": [ { "span": 12, "spacer": "6mm" } ]}},
      { "row": { "cols": [
        { "span": 12, "elements": [
          { "type": "text", "content": "Highlights", "style": { "size": 14, "bold": true } },
          { "type": "spacer", "height": "2mm" },
          { "type": "list", "list": { "items": [
            "Self-serve signups up 32%",
            "Enterprise pipeline doubled",
            "Support response time under 2 hours"
          ]}}
        ]}
      ]}}
    ]},
    { "body": [
      { "row": { "cols": [
        { "span": 12, "elements": [
          { "type": "text", "content": "Revenue by region", "style": { "size": 14, "bold": true } },
          { "type": "spacer", "height": "3mm" },
          { "type": "table", "table": {
            "header": ["Region", "Q2", "Q3", "Change"],
            "rows": [
              ["North America", "$620K", "$731K", "+17.9%"],
              ["Europe", "$310K", "$372K", "+20.0%"],
              ["Asia Pacific", "$120K", "$137K", "+14.2%"]
            ],
            "columnWidths": [40, 20, 20, 20],
            "columnAlign": ["left", "right", "right", "right"],
            "headerStyle": { "color": "white", "background": "#0D47A1" },
            "stripeColor": "#F5F5F5"
          }},
          { "type": "spacer", "height": "6mm" },
          { "type": "text", "content": "Next steps", "style": { "size": 14, "bold": true } },
          { "type": "spacer", "height": "2mm" },
          { "type": "list", "list": { "type": "ordered", "items": [
            "Expand the APAC sales team",
            "Launch annual billing",
            "Publish the Q4 roadmap"
          ]}}
        ]}
      ]}}
    ]}
  ]
}
```

#### `04_japanese.json`

```json
{
  "page": { "size": "A4", "margins": "20mm" },
  "metadata": { "title": "御見積書", "author": "株式会社サンプル" },
  "body": [
    { "row": { "cols": [
      { "span": 12, "text": "御見積書", "style": { "size": 24, "bold": true, "align": "center", "letterSpacing": 4 } }
    ]}},
    { "row": { "cols": [ { "span": 12, "spacer": "8mm" } ]}},
    { "row": { "cols": [
      { "span": 7, "elements": [
        { "type": "text", "content": "株式会社グローバル 御中", "style": { "size": 14, "bold": true } },
        { "type": "spacer", "height": "2mm" },
        { "type": "text", "content": "下記の通りお見積り申し上げます。" }
      ]},
      { "span": 5, "elements": [
        { "type": "text", "content": "株式会社サンプル", "style": { "bold": true, "align": "right" } },
        { "type": "text", "content": "〒100-0001 東京都千代田区1-1", "style": { "size": 9, "align": "right" } },
        { "type": "text", "content": "発行日 2026年11月9日", "style": { "size": 9, "align": "right" } }
      ]}
    ]}},
    { "row": { "cols": [ { "span": 12, "spacer": "6mm" } ]}},
    { "row": { "cols": [
      { "span": 12, "table": {
        "header": ["品目", "数量", "単価", "金額"],
        "rows": [
          ["PDF 生成ライブラリ導入支援", "1", "¥300,000", "¥300,000"],
          ["帳票テンプレート作成（請求書・納品書）", "2", "¥80,000", "¥160,000"],
          ["保守サポート（12ヶ月）", "1", "¥120,000", "¥120,000"]
        ],
        "columnWidths": [52, 12, 18, 18],
        "columnAlign": ["left", "right", "right", "right"],
        "headerStyle": { "color": "white", "background": "#263238" },
        "cellBorder": { "width": "0.5pt", "color": "gray(0.75)" },
        "borderCollapse": true
      }}
    ]}},
    { "row": { "cols": [ { "span": 12, "spacer": "4mm" } ]}},
    { "row": { "cols": [
      { "span": 7, "text": "" },
      { "span": 5, "box": {
        "padding": "3mm", "background": "#ECEFF1",
        "elements": [
          { "type": "text", "content": "合計金額（税込） ¥638,000", "style": { "size": 13, "bold": true, "align": "right" } }
        ]
      }}
    ]}}
  ]
}
```

#### `05_absolute_stamp.json`

```json
{
  "page": { "size": "A5", "orientation": "landscape", "margins": "12mm", "background": { "color": "#FAFAF7" } },
  "body": [
    { "row": { "cols": [
      { "span": 12, "box": {
        "padding": "8mm",
        "background": "white",
        "border": { "width": "1pt", "color": "#B0BEC5" },
        "borderRadius": "6pt",
        "elements": [
          { "type": "text", "content": "Certificate of Completion", "style": { "size": 22, "bold": true, "align": "center", "color": "#37474F" } },
          { "type": "spacer", "height": "6mm" },
          { "type": "text", "content": "This certifies that", "style": { "align": "center", "color": "gray(0.45)" } },
          { "type": "spacer", "height": "2mm" },
          { "type": "text", "content": "Jordan Lee", "style": { "size": 26, "italic": true, "align": "center" } },
          { "type": "spacer", "height": "2mm" },
          { "type": "text", "content": "has completed the gpdf JSON authoring course.", "style": { "align": "center", "color": "gray(0.45)" } },
          { "type": "spacer", "height": "8mm" },
          { "type": "link", "content": "Verify at gpdf.dev", "style": { "align": "center", "size": 9, "link": "https://gpdf.dev" } }
        ]
      }}
    ]}}
  ],
  "absolute": [
    { "x": "158mm", "y": "88mm", "width": "30mm", "origin": "page", "elements": [
      { "type": "text", "content": "VERIFIED", "style": { "size": 10, "bold": true, "align": "center", "color": "white", "background": "#C62828", "padding": "2mm", "borderRadius": "3pt" } }
    ]}
  ]
}
```
