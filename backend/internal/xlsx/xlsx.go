// Package xlsx reads and writes the small Excel tables SPS imports and exports. Reading maps columns by
// header name, so the order of columns in a user's file does not matter.
package xlsx

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

// Limits of one import file (docs/api.md): the handler checks the byte size, Read the rows.
const (
	MaxBytes = 2 << 20
	MaxRows  = 5000
)

var (
	ErrNotXLSX     = errors.New("xlsx: not an Excel file")
	ErrNoHeader    = errors.New("xlsx: header row is empty")
	ErrTooManyRows = errors.New("xlsx: too many rows")
)

// Row is one data row. N is the 1-based row number in the sheet (what the user sees in Excel); Cells holds
// trimmed texts by the header the column was matched to.
type Row struct {
	N     int
	Cells map[string]string
}

// Table is the first sheet of a file: the headers that were found and the data rows below them.
type Table struct {
	Headers []string
	Rows    []Row
}

// Has reports whether the file has a column with this header.
func (t Table) Has(header string) bool {
	for _, h := range t.Headers {
		if h == header {
			return true
		}
	}
	return false
}

// The upload is capped at MaxBytes compressed; these cap what it may expand to (a zip bomb) while parsing.
const (
	unzipLimit    = 32 << 20
	unzipXMLLimit = 16 << 20
	maxEntries    = 100
	maxRatio      = 200
	maxColumns    = 64 // columns that are read or filled from merged ranges
)

// checkArchive refuses what is not a zip or looks like a zip bomb before the workbook parser sees it: too
// many entries, or an entry (or the sum) that expands far beyond what a 5000-row table needs.
func checkArchive(data []byte) error {
	if len(data) < 4 || string(data[:4]) != "PK\x03\x04" {
		return ErrNotXLSX
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil || len(zr.File) > maxEntries {
		return ErrNotXLSX
	}
	var total uint64
	for _, e := range zr.File {
		total += e.UncompressedSize64
		if total > unzipLimit {
			return ErrNotXLSX
		}
		if e.CompressedSize64 > 0 && e.UncompressedSize64/e.CompressedSize64 > maxRatio && e.UncompressedSize64 > 1<<20 {
			return ErrNotXLSX
		}
	}
	return nil
}

func norm(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

// Read parses the first sheet. `want` lists the canonical header names; a column whose header equals one of
// them (ignoring case and spaces) is stored under the canonical name, other columns are ignored. Merged cells
// repeat their value in every covered cell. Completely empty rows are skipped but keep their numbers.
func Read(data []byte, want []string) (Table, error) {
	if err := checkArchive(data); err != nil {
		return Table{}, err
	}
	f, err := excelize.OpenReader(bytes.NewReader(data), excelize.Options{UnzipSizeLimit: unzipLimit, UnzipXMLSizeLimit: unzipXMLLimit})
	if err != nil {
		return Table{}, ErrNotXLSX
	}
	defer f.Close()
	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return Table{}, ErrNotXLSX
	}
	sheet := sheets[0]
	grid, err := f.GetRows(sheet)
	if err != nil {
		return Table{}, ErrNotXLSX
	}
	if len(grid) > MaxRows*4 { // data far below the header: almost all of it is empty rows
		return Table{}, ErrTooManyRows
	}
	fillMerged(f, sheet, grid)
	if len(grid) == 0 {
		return Table{}, ErrNoHeader
	}

	index := map[int]string{} // column → canonical header
	canonical := map[string]string{}
	for _, w := range want {
		canonical[norm(w)] = w
	}
	var t Table
	for c, h := range grid[0] {
		if name, ok := canonical[norm(h)]; ok {
			if _, dup := index[c]; !dup {
				index[c] = name
				t.Headers = append(t.Headers, name)
			}
		}
	}
	if len(index) == 0 {
		return Table{}, ErrNoHeader
	}
	for i, line := range grid[1:] {
		row := Row{N: i + 2, Cells: map[string]string{}}
		empty := true
		for c, name := range index {
			v := ""
			if c < len(line) {
				v = strings.TrimSpace(line[c])
			}
			if v != "" {
				empty = false
			}
			row.Cells[name] = v
		}
		if empty {
			continue
		}
		if len(t.Rows) >= MaxRows {
			return Table{}, ErrTooManyRows
		}
		t.Rows = append(t.Rows, row)
	}
	return t, nil
}

// fillMerged copies the value of the top-left cell of every merged range into the other cells of the range
// (Excel keeps the value only in the first cell).
func fillMerged(f *excelize.File, sheet string, grid [][]string) {
	merged, err := f.GetMergeCells(sheet)
	if err != nil {
		return
	}
	for _, m := range merged {
		value := m.GetCellValue()
		c1, r1, err1 := excelize.CellNameToCoordinates(m.GetStartAxis())
		c2, r2, err2 := excelize.CellNameToCoordinates(m.GetEndAxis())
		if err1 != nil || err2 != nil {
			continue
		}
		// A tiny file can merge A1:XFD1048576; only the columns an import can use are ever filled.
		c2 = min(c2, maxColumns)
		for r := r1; r <= r2; r++ {
			if r > len(grid) {
				break // rows past the end of the data hold nothing
			}
			for c := c1; c <= c2; c++ {
				for len(grid[r-1]) < c {
					grid[r-1] = append(grid[r-1], "")
				}
				grid[r-1][c-1] = value
			}
		}
	}
}

// dateLayouts are the spellings accepted in a date column: ISO, the Russian and Kazakh dotted form, and the
// short US form Excel shows for a date-formatted cell.
var dateLayouts = []string{"2006-01-02", "02.01.2006", "2.1.2006", "01-02-06", "1/2/06", "1/2/2006", "02-Jan-06"}

// ParseDate reads a date cell: a text in one of the accepted layouts or an Excel serial number (days since
// 1899-12-30).
func ParseDate(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, false
	}
	for _, l := range dateLayouts {
		if t, err := time.Parse(l, s); err == nil {
			return t, true
		}
	}
	if n, err := strconv.ParseFloat(s, 64); err == nil && n > 0 && n < 2958466 {
		t, err := excelize.ExcelDateToTime(n, false)
		if err == nil {
			return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC), true
		}
	}
	return time.Time{}, false
}

// Write builds a one-sheet workbook with a bold header row. Cell values may be strings, numbers or
// time.Time (written as an ISO date).
func Write(sheet string, headers []string, rows [][]any) ([]byte, error) {
	sheet = sheetName(sheet)
	f := excelize.NewFile()
	defer f.Close()
	if err := f.SetSheetName("Sheet1", sheet); err != nil {
		return nil, err
	}
	bold, err := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}})
	if err != nil {
		return nil, err
	}
	put := func(col, row int, v any) error {
		name, err := excelize.CoordinatesToCellName(col, row)
		if err != nil {
			return err
		}
		if t, ok := v.(time.Time); ok {
			v = t.Format("2006-01-02")
		}
		return f.SetCellValue(sheet, name, v)
	}
	for c, h := range headers {
		if err := put(c+1, 1, h); err != nil {
			return nil, err
		}
	}
	if len(headers) > 0 {
		last, _ := excelize.CoordinatesToCellName(len(headers), 1)
		if err := f.SetCellStyle(sheet, "A1", last, bold); err != nil {
			return nil, err
		}
	}
	for r, row := range rows {
		for c, v := range row {
			if err := put(c+1, r+2, v); err != nil {
				return nil, fmt.Errorf("xlsx: row %d: %w", r+2, err)
			}
		}
	}
	for c := range headers {
		name, _ := excelize.ColumnNumberToName(c + 1)
		_ = f.SetColWidth(sheet, name, name, 20)
	}
	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// sheetName makes a valid Excel sheet name: at most 31 characters, none of []:*?/\\, not empty.
func sheetName(s string) string {
	var b []rune
	for _, r := range s {
		switch r {
		case '[', ']', ':', '*', '?', '/', '\\':
			r = '-'
		}
		b = append(b, r)
	}
	if len(b) > 31 {
		b = b[:31]
	}
	out := strings.Trim(string(b), "'")
	if out == "" {
		return "Sheet1"
	}
	return out
}
