package xlsx

import (
	"archive/zip"
	"bytes"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"
)

func build(t *testing.T, fill func(f *excelize.File)) []byte {
	t.Helper()
	f := excelize.NewFile()
	fill(f)
	buf, err := f.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestReadMapsColumnsByHeaderInAnyOrder(t *testing.T) {
	data := build(t, func(f *excelize.File) {
		_ = f.SetSheetRow("Sheet1", "A1", &[]any{"Name", " EMAIL ", "ignored"})
		_ = f.SetSheetRow("Sheet1", "A2", &[]any{"Aigerim", "a@x.kz", 1})
		_ = f.SetSheetRow("Sheet1", "A4", &[]any{"Bek", "b@x.kz", 2}) // row 3 is empty
	})
	tab, err := Read(data, []string{"email", "name", "group"})
	if err != nil {
		t.Fatal(err)
	}
	if !tab.Has("email") || !tab.Has("name") || tab.Has("group") {
		t.Errorf("headers: %v", tab.Headers)
	}
	if len(tab.Rows) != 2 || tab.Rows[0].N != 2 || tab.Rows[1].N != 4 {
		t.Fatalf("rows: %+v", tab.Rows)
	}
	if tab.Rows[0].Cells["email"] != "a@x.kz" || tab.Rows[1].Cells["name"] != "Bek" {
		t.Errorf("cells: %+v", tab.Rows)
	}
}

func TestReadFillsMergedCells(t *testing.T) {
	data := build(t, func(f *excelize.File) {
		_ = f.SetSheetRow("Sheet1", "A1", &[]any{"group", "name"})
		_ = f.SetSheetRow("Sheet1", "A2", &[]any{"IS-23-1", "A"})
		_ = f.SetSheetRow("Sheet1", "B3", &[]any{"B"})
		_ = f.MergeCell("Sheet1", "A2", "A3")
	})
	tab, err := Read(data, []string{"group", "name"})
	if err != nil {
		t.Fatal(err)
	}
	if len(tab.Rows) != 2 || tab.Rows[1].Cells["group"] != "IS-23-1" {
		t.Errorf("merged value not repeated: %+v", tab.Rows)
	}
}

func TestReadRejectsBadInput(t *testing.T) {
	if _, err := Read([]byte("not a zip"), []string{"a"}); err != ErrNotXLSX {
		t.Errorf("garbage: %v", err)
	}
	data := build(t, func(f *excelize.File) { _ = f.SetSheetRow("Sheet1", "A1", &[]any{"x", "y"}) })
	if _, err := Read(data, []string{"email"}); err != ErrNoHeader {
		t.Errorf("no known header: %v", err)
	}
}

func TestReadRowLimit(t *testing.T) {
	data := build(t, func(f *excelize.File) {
		_ = f.SetSheetRow("Sheet1", "A1", &[]any{"n"})
		for i := 2; i <= MaxRows+2; i++ {
			c, _ := excelize.CoordinatesToCellName(1, i)
			_ = f.SetCellValue("Sheet1", c, i)
		}
	})
	if _, err := Read(data, []string{"n"}); err != ErrTooManyRows {
		t.Errorf("want ErrTooManyRows, got %v", err)
	}
}

func TestParseDate(t *testing.T) {
	want := time.Date(2026, 9, 7, 0, 0, 0, 0, time.UTC)
	for _, in := range []string{"2026-09-07", "07.09.2026", "7.9.2026", "09-07-26", "9/7/26", "46272"} {
		got, ok := ParseDate(in)
		if !ok || !got.Equal(want) {
			t.Errorf("%q: got %v %v, want %v", in, got, ok, want)
		}
	}
	for _, in := range []string{"", "abc", "2026-13-40", "-5"} {
		if _, ok := ParseDate(in); ok {
			t.Errorf("%q must not parse", in)
		}
	}
}

func TestWriteThenRead(t *testing.T) {
	b, err := Write("Grades", []string{"email", "total", "date"}, [][]any{
		{"a@x.kz", 85.5, time.Date(2026, 9, 7, 0, 0, 0, 0, time.UTC)},
	})
	if err != nil {
		t.Fatal(err)
	}
	tab, err := Read(b, []string{"email", "total", "date"})
	if err != nil {
		t.Fatal(err)
	}
	if len(tab.Rows) != 1 || tab.Rows[0].Cells["total"] != "85.5" || tab.Rows[0].Cells["date"] != "2026-09-07" {
		t.Errorf("round trip: %+v", tab.Rows)
	}
}

// withMergeRange adds `<mergeCell ref=...>` to the sheet XML directly: excelize's own MergeCell would
// create every covered cell, which is exactly the cost a hostile file avoids paying on disk.
func withMergeRange(t *testing.T, book []byte, ref string) []byte {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(book), int64(len(book)))
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	zw := zip.NewWriter(&out)
	for _, e := range zr.File {
		rc, _ := e.Open()
		body, _ := io.ReadAll(rc)
		_ = rc.Close()
		if e.Name == "xl/worksheets/sheet1.xml" {
			x := strings.Replace(string(body), "</sheetData>", `</sheetData><mergeCells count="1"><mergeCell ref="`+ref+`"/></mergeCells>`, 1)
			if x == string(body) {
				t.Fatal("no sheetData to extend")
			}
			body = []byte(x)
		}
		w, _ := zw.Create(e.Name)
		_, _ = w.Write(body)
	}
	_ = zw.Close()
	return out.Bytes()
}

func TestReadSurvivesAHugeMergedRange(t *testing.T) {
	book := build(t, func(f *excelize.File) {
		_ = f.SetSheetRow("Sheet1", "A1", &[]any{"email", "name"})
		_ = f.SetSheetRow("Sheet1", "A2", &[]any{"a@x.kz", "A"})
	})
	data := withMergeRange(t, book, "A1:XFD1048576")
	start := time.Now()
	_, _ = Read(data, []string{"email", "name"}) // the result does not matter, the cost does
	if d := time.Since(start); d > 2*time.Second {
		t.Fatalf("a merged range made Read take %v", d)
	}
}

func TestReadRefusesZipBombsAndNonZips(t *testing.T) {
	if _, err := Read([]byte("PK\x03\x04 but not a zip"), []string{"a"}); err != ErrNotXLSX {
		t.Errorf("garbage with a zip signature: %v", err)
	}
	if _, err := Read([]byte("plain text"), []string{"a"}); err != ErrNotXLSX {
		t.Errorf("plain text: %v", err)
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("xl/junk.bin")
	_, _ = w.Write(make([]byte, 40<<20)) // 40 MB of zeros compress to a few KB
	_ = zw.Close()
	if buf.Len() > MaxBytes {
		t.Fatalf("the bomb is %d bytes, it must fit the upload limit", buf.Len())
	}
	if _, err := Read(buf.Bytes(), []string{"a"}); err != ErrNotXLSX {
		t.Errorf("zip bomb: %v", err)
	}
}

func TestWriteAcceptsAnyTitleAsSheetName(t *testing.T) {
	for _, title := range []string{"IS/23:1", "A very long group name that Excel would never accept", "", "'quoted'"} {
		b, err := Write(title, []string{"a"}, [][]any{{1.5}})
		if err != nil {
			t.Fatalf("%q: %v", title, err)
		}
		if _, err := Read(b, []string{"a"}); err != nil {
			t.Errorf("%q: %v", title, err)
		}
	}
}
