package report

import (
	"bytes"
	"os"
	"os/exec"
	"strings"
	"testing"
)

const kazakh = "әғқңөұүһі ӘҒҚҢӨҰҮҺІ"

func TestFontDrawsRussianAndKazakhLetters(t *testing.T) {
	d, err := New(false)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range kazakh + "абвгдеёжзийклмнопрстуфхцчшщъыьэюя" {
		if r == ' ' {
			continue
		}
		if !d.HasGlyph(r) {
			t.Errorf("the font has no glyph for %q", r)
		}
	}
}

func TestDocRendersAPDFWithTheText(t *testing.T) {
	d, err := New(true)
	if err != nil {
		t.Fatal(err)
	}
	d.Title("Транскрипт " + kazakh)
	d.Paragraph(strings.Repeat("Сөз ", 80))
	rows := make([][]string, 90) // more than one page: the header must repeat
	for i := range rows {
		rows[i] = []string{"Дискретная математика", "85", strings.Repeat("ұзын мәтін ", 20)}
	}
	d.Table([]string{"Предмет", "Итог", "Заметка"}, []float64{3, 1, 3}, rows)
	b, err := d.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(b, []byte("%PDF-")) {
		t.Fatalf("not a PDF: %q", b[:8])
	}
	if !strings.Contains(d.Text(), "Транскрипт "+kazakh) {
		t.Error("Text() lost the title")
	}
	if _, err := d.Bytes(); err == nil {
		t.Error("a finished document must not be finished twice")
	}
	// when poppler is installed, check the real text of the PDF too (CI without it skips this part)
	if _, err := exec.LookPath("pdftotext"); err != nil {
		return
	}
	dir := t.TempDir()
	if err := os.WriteFile(dir+"/a.pdf", b, 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("pdftotext", dir+"/a.pdf", "-").Output()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), kazakh) {
		t.Errorf("the PDF text does not contain the Kazakh letters: %.200q", out)
	}
	if strings.Count(string(out), "Заметка") < 2 {
		t.Error("the table header must repeat on every page")
	}
}

// Every language has every label, so a document never shows a Russian word between Kazakh ones.
func TestLabelsHaveTheSameKeysInEveryLanguage(t *testing.T) {
	for _, lang := range []Lang{"kk", "en"} {
		for key := range labels["ru"] {
			if labels[lang][key] == "" {
				t.Errorf("%s misses %q", lang, key)
			}
		}
		for key := range labels[lang] {
			if _, ok := labels["ru"][key]; !ok {
				t.Errorf("%s has %q that ru does not", lang, key)
			}
		}
	}
}

func TestTFallsBack(t *testing.T) {
	if T("en", "title.transcript") != "Transcript" || T("kk", "gpa") != "GPA" {
		t.Error("lookup")
	}
	if T("en", "no.such.key") != "no.such.key" {
		t.Error("an unknown key shows as itself")
	}
	if Normalize("de") != "ru" || Normalize("kk") != "kk" {
		t.Error("Normalize")
	}
}
