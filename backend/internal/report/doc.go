// Package report builds the PDF documents (transcript, portfolio, group report). Text is set in an embedded
// Noto Sans (SIL OFL, see fonts/OFL.txt) so Russian and Kazakh letters render without a system font.
package report

import (
	"embed"
	"fmt"
	"strings"

	"github.com/signintech/gopdf"
)

//go:embed fonts/NotoSans-Regular.ttf fonts/NotoSans-Bold.ttf fonts/OFL.txt
var fontFS embed.FS

const (
	family     = "noto"
	margin     = 40.0
	bodySize   = 10.0
	rowHeight  = 18.0
	lineHeight = 14.0
)

// Doc is a PDF being written top to bottom; pages are added as needed. It also keeps the plain text of
// everything it wrote (Text), which is what tests assert on.
type Doc struct {
	pdf    *gopdf.GoPdf
	pageW  float64
	pageH  float64
	y      float64
	text   strings.Builder
	closed bool
}

// New starts an A4 document, portrait or landscape.
func New(landscape bool) (*Doc, error) {
	size := gopdf.PageSizeA4
	if landscape {
		size = gopdf.PageSizeA4Landscape
	}
	d := &Doc{pdf: &gopdf.GoPdf{}, pageW: size.W, pageH: size.H}
	d.pdf.Start(gopdf.Config{PageSize: *size})
	for style, file := range map[string]string{"": "fonts/NotoSans-Regular.ttf", "B": "fonts/NotoSans-Bold.ttf"} {
		b, err := fontFS.ReadFile(file)
		if err != nil {
			return nil, err
		}
		opt := gopdf.TtfOption{Style: 0}
		if style == "B" {
			opt.Style = gopdf.Bold
		}
		if err := d.pdf.AddTTFFontDataWithOption(family, b, opt); err != nil {
			return nil, fmt.Errorf("report: font %s: %w", file, err)
		}
	}
	d.page()
	return d, nil
}

func (d *Doc) page() {
	d.pdf.AddPage()
	d.y = margin
}

func (d *Doc) setFont(bold bool, size float64) {
	style := ""
	if bold {
		style = "B"
	}
	_ = d.pdf.SetFont(family, style, size)
}

// width is the printable width.
func (d *Doc) width() float64 { return d.pageW - 2*margin }

// room makes sure h points fit on the page, starting a new one if not. It reports whether it did.
func (d *Doc) room(h float64) bool {
	if d.y+h <= d.pageH-margin {
		return false
	}
	d.page()
	return true
}

func (d *Doc) put(x, y float64, s string) {
	d.pdf.SetXY(x, y)
	_ = d.pdf.Cell(nil, s)
}

// Title writes the document title in large bold type.
func (d *Doc) Title(s string) {
	d.room(30)
	d.setFont(true, 18)
	d.put(margin, d.y, s)
	d.y += 28
	d.text.WriteString(s + "\n")
}

// Heading writes a section heading.
func (d *Doc) Heading(s string) {
	d.room(34)
	d.y += 8
	d.setFont(true, 12)
	d.put(margin, d.y, s)
	d.y += 20
	d.text.WriteString(s + "\n")
}

// Paragraph writes wrapped body text.
func (d *Doc) Paragraph(s string) {
	d.setFont(false, bodySize)
	for _, line := range d.wrap(s, d.width()) {
		d.room(lineHeight)
		d.put(margin, d.y, line)
		d.y += lineHeight
	}
	d.text.WriteString(s + "\n")
}

// Space adds vertical space.
func (d *Doc) Space(h float64) { d.y += h }

// wrap breaks s into lines no wider than w.
func (d *Doc) wrap(s string, w float64) []string {
	var lines []string
	cur := ""
	for _, word := range strings.Fields(s) {
		try := word
		if cur != "" {
			try = cur + " " + word
		}
		if width, err := d.pdf.MeasureTextWidth(try); err == nil && width > w && cur != "" {
			lines = append(lines, cur)
			cur = word
			continue
		}
		cur = try
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	return lines
}

// fit cuts s with an ellipsis so it is not wider than w.
func (d *Doc) fit(s string, w float64) string {
	if width, err := d.pdf.MeasureTextWidth(s); err != nil || width <= w {
		return s
	}
	runes := []rune(s)
	for len(runes) > 1 {
		runes = runes[:len(runes)-1]
		if width, _ := d.pdf.MeasureTextWidth(string(runes) + "…"); width <= w {
			return string(runes) + "…"
		}
	}
	return string(runes)
}

// Table draws a table: weights set the relative column widths; the header repeats on every page. Cells
// longer than their column are cut with an ellipsis.
func (d *Doc) Table(headers []string, weights []float64, rows [][]string) {
	var sum float64
	for _, w := range weights {
		sum += w
	}
	widths := make([]float64, len(weights))
	for i, w := range weights {
		widths[i] = d.width() * w / sum
	}
	head := func() {
		d.setFont(true, bodySize)
		d.pdf.SetFillColor(238, 240, 245)
		d.pdf.RectFromUpperLeftWithStyle(margin, d.y-3, d.width(), rowHeight, "F")
		d.pdf.SetTextColor(20, 24, 33)
		x := margin
		for i, h := range headers {
			d.put(x+4, d.y, d.fit(h, widths[i]-8))
			x += widths[i]
		}
		d.y += rowHeight
	}
	d.room(rowHeight * 2)
	head()
	d.text.WriteString(strings.Join(headers, " | ") + "\n")
	for _, r := range rows {
		if d.room(rowHeight) {
			head()
		}
		d.setFont(false, bodySize)
		d.pdf.SetStrokeColor(225, 228, 235)
		d.pdf.Line(margin, d.y+rowHeight-4, margin+d.width(), d.y+rowHeight-4)
		x := margin
		for i, c := range r {
			if i >= len(widths) {
				break
			}
			d.put(x+4, d.y, d.fit(c, widths[i]-8))
			x += widths[i]
		}
		d.y += rowHeight
		d.text.WriteString(strings.Join(r, " | ") + "\n")
	}
	d.y += 6
}

// Text is everything written so far as plain text, one line per paragraph or table row.
func (d *Doc) Text() string { return d.text.String() }

// Bytes finishes the document.
func (d *Doc) Bytes() ([]byte, error) {
	if d.closed {
		return nil, fmt.Errorf("report: document already finished")
	}
	d.closed = true
	b := d.pdf.GetBytesPdf()
	if len(b) == 0 {
		return nil, fmt.Errorf("report: empty document")
	}
	return b, nil
}

// HasGlyph reports whether the embedded font draws r (used by tests and by callers that want to warn).
func (d *Doc) HasGlyph(r rune) bool {
	d.setFont(false, bodySize)
	ok, err := d.pdf.IsCurrFontContainGlyph(r)
	return err == nil && ok
}
