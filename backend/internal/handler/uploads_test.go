package handler

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"sps/internal/service"
)

var (
	pdfBytes = []byte("%PDF-1.4\n1 0 obj\n<< /Type /Catalog >>\nendobj\ntrailer\n<< /Root 1 0 R >>\n%%EOF\n")
	pngBytes = []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x06\x00\x00\x00\x1f\x15\xc4\x89")
	jpgBytes = []byte("\xff\xd8\xff\xe0\x00\x10JFIF\x00\x01\x01\x00\x00\x01\x00\x01\x00\x00\xff\xd9")
	exeBytes = append([]byte("MZ\x90\x00\x03\x00\x00\x00\x04\x00\x00\x00\xff\xff\x00\x00"), bytes.Repeat([]byte{0}, 200)...)
)

func (e *achEnv) upload(t *testing.T, c *http.Cookie, filename string, data []byte) (int, []byte) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	if filename != "" {
		part, err := mw.CreateFormFile("file", filename)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = part.Write(data)
	}
	_ = mw.Close()
	req := httptest.NewRequest("POST", "/api/v1/uploads", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	if c != nil {
		req.AddCookie(c)
	}
	w := httptest.NewRecorder()
	e.router.ServeHTTP(w, req)
	return w.Code, w.Body.Bytes()
}

func fileErr(t *testing.T, raw []byte) string {
	t.Helper()
	var b errBody
	_ = json.Unmarshal(raw, &b)
	return b.Error.Fields["file"]
}

func TestUploadAllowedTypes(t *testing.T) {
	e := newAchEnv(t)
	for name, data := range map[string][]byte{"certificate.pdf": pdfBytes, "photo.png": pngBytes, "scan.jpg": jpgBytes} {
		code, raw := e.upload(t, e.student, name, data)
		var f service.FileDTO
		_ = json.Unmarshal(raw, &f)
		if code != 201 || f.ID == "" || f.Name != name || f.URL != "/api/v1/uploads/"+f.ID {
			t.Errorf("%s: %d %s", name, code, raw)
		}
	}
}

func TestUploadRejectsWhatIsNotAnAllowedFile(t *testing.T) {
	e := newAchEnv(t)
	cases := map[string][]byte{
		"virus.pdf": exeBytes,                            // an executable renamed to .pdf
		"notes.pdf": []byte("just some text, not a pdf"), // text with a pdf name
		"page.png":  []byte("<html><script>alert(1)</script></html>"),
		"empty.pdf": {},
	}
	for name, data := range cases {
		code, raw := e.upload(t, e.student, name, data)
		want := "invalid"
		if len(data) == 0 {
			want = "required"
		}
		if code != 422 || fileErr(t, raw) != want {
			t.Errorf("%s: %d %s", name, code, raw)
		}
	}
	// a real PDF with a wrong extension is accepted by its content (and stored under its real type)
	if code, raw := e.upload(t, e.student, "really-a-pdf.txt", pdfBytes); code != 201 {
		t.Errorf("content decides, not the name: %d %s", code, raw)
	}
	entries, _ := os.ReadDir(e.uploadDir)
	for _, en := range entries {
		if strings.Contains(en.Name(), "virus") || strings.HasSuffix(en.Name(), ".exe") {
			t.Errorf("a rejected file reached the disk: %s", en.Name())
		}
	}
}

func TestUploadSizeLimit(t *testing.T) {
	e := newAchEnv(t)
	big := append(append([]byte{}, pdfBytes...), bytes.Repeat([]byte("a"), 5<<20)...) // just over 5 MB
	if code, raw := e.upload(t, e.student, "big.pdf", big); code != 422 || fileErr(t, raw) != "too_long" {
		t.Errorf("over 5 MB: %d %s", code, raw)
	}
	exact := append(append([]byte{}, pdfBytes...), bytes.Repeat([]byte("a"), (5<<20)-len(pdfBytes))...) // exactly 5 MB
	if code, raw := e.upload(t, e.student, "exact.pdf", exact); code != 201 {
		t.Errorf("exactly 5 MB: %d %s", code, raw)
	}
	huge := bytes.Repeat([]byte("a"), 7<<20)
	if code, _ := e.upload(t, e.student, "huge.pdf", huge); code != 422 {
		t.Errorf("far over the limit: %d", code)
	}
}

func TestUploadStorage(t *testing.T) {
	e := newAchEnv(t)
	code, raw := e.upload(t, e.student, "../../etc/passwd.pdf", pdfBytes)
	var f service.FileDTO
	_ = json.Unmarshal(raw, &f)
	if code != 201 || f.Name != "passwd.pdf" {
		t.Fatalf("%d %s", code, raw)
	}
	entries, _ := os.ReadDir(e.uploadDir)
	if len(entries) != 1 {
		t.Fatalf("%d files in the upload directory", len(entries))
	}
	name := entries[0].Name()
	if strings.Contains(name, "passwd") || !strings.HasSuffix(name, ".pdf") || len(name) != 36 {
		t.Errorf("stored name %q must be random", name)
	}
	if info, _ := os.Stat(filepath.Join(e.uploadDir, name)); info.Mode().Perm() != 0o600 {
		t.Errorf("file mode %v", info.Mode())
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(e.uploadDir), "etc")); err == nil {
		t.Error("a path in the client name escaped the upload directory")
	}
	// the same name uploaded twice gets two different files
	e.upload(t, e.student, "../../etc/passwd.pdf", pdfBytes)
	if entries, _ = os.ReadDir(e.uploadDir); len(entries) != 2 {
		t.Errorf("%d files after two uploads", len(entries))
	}
}

func TestUploadMissingFilePart(t *testing.T) {
	e := newAchEnv(t)
	if code, raw := e.upload(t, e.student, "", nil); code != 422 || fileErr(t, raw) != "required" {
		t.Errorf("%d %s", code, raw)
	}
}

func TestDownloadAccess(t *testing.T) {
	e := newAchEnv(t)
	_, raw := e.upload(t, e.student, "my cert.pdf", pdfBytes)
	var f service.FileDTO
	_ = json.Unmarshal(raw, &f)

	// the owner, the advisor of the owner's group and the dean get the bytes
	for name, c := range map[string]*http.Cookie{"owner": e.student, "advisor": e.advisor, "dean": e.dean} {
		w := httptest.NewRecorder()
		req := httptest.NewRequest("GET", f.URL, nil)
		req.AddCookie(c)
		e.router.ServeHTTP(w, req)
		if w.Code != 200 || !bytes.Equal(w.Body.Bytes(), pdfBytes) {
			t.Errorf("%s: %d", name, w.Code)
			continue
		}
		if ct := w.Header().Get("Content-Type"); ct != "application/pdf" {
			t.Errorf("%s: content type %q", name, ct)
		}
		if cd := w.Header().Get("Content-Disposition"); !strings.HasPrefix(cd, "inline") || !strings.Contains(cd, "my cert.pdf") {
			t.Errorf("%s: content disposition %q", name, cd)
		}
		if w.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("%s: nosniff missing", name)
		}
	}
	// another student and the advisor of another group get 404; a teacher 403; anonymous 401
	for name, tc := range map[string]struct {
		c    *http.Cookie
		want int
	}{
		"another student": {e.other, 404}, "advisor of another group": {e.foreignAdvisor, 404},
		"teacher": {e.teacher, 403}, "anonymous": {nil, 401},
	} {
		if code, _ := e.do(t, "GET", f.URL, "", tc.c); code != tc.want {
			t.Errorf("%s: %d, want %d", name, code, tc.want)
		}
	}
	if code, _ := e.do(t, "GET", "/api/v1/uploads/not-a-uuid", "", e.student); code != 404 {
		t.Errorf("malformed id: %d", code)
	}
	// a row whose file vanished from the disk is a 404, not a 500
	entries, _ := os.ReadDir(e.uploadDir)
	_ = os.Remove(filepath.Join(e.uploadDir, entries[0].Name()))
	if code, _ := e.do(t, "GET", f.URL, "", e.student); code != 404 {
		t.Errorf("missing file: %d", code)
	}
}

func TestUploadedFileCanBeAttachedToAnAchievement(t *testing.T) {
	e := newAchEnv(t)
	_, raw := e.upload(t, e.student, "proof.pdf", pdfBytes)
	var f service.FileDTO
	_ = json.Unmarshal(raw, &f)
	a := e.create(t, e.student, body("CERTIFICATE", "PRIZE", `"fileId":"`+f.ID+`"`))
	if a.File == nil || a.File.ID != f.ID || a.File.Name != "proof.pdf" {
		t.Errorf("attached file: %+v", a.File)
	}
	// the advisor opens the proof through the achievement's file url
	if code, body := e.do(t, "GET", a.File.URL, "", e.advisor); code != 200 || !bytes.Equal(body, pdfBytes) {
		t.Errorf("advisor opens the proof: %d", code)
	}
}

func TestUploadsAreRateLimitedPerUser(t *testing.T) {
	e := newAchEnv(t)
	for i := 1; i <= 20; i++ {
		if code, raw := e.upload(t, e.student, "p.pdf", pdfBytes); code != 201 {
			t.Fatalf("upload %d: %d %s", i, code, raw)
		}
	}
	if code, _ := e.upload(t, e.student, "p.pdf", pdfBytes); code != 429 {
		t.Errorf("21st upload in an hour: %d", code)
	}
	// another student has their own allowance
	if code, _ := e.upload(t, e.other, "p.pdf", pdfBytes); code != 201 {
		t.Errorf("other student: %d", code)
	}
}

func TestDownloadCannotBeFramed(t *testing.T) {
	e := newAchEnv(t)
	_, raw := e.upload(t, e.student, "p.pdf", pdfBytes)
	var f service.FileDTO
	_ = json.Unmarshal(raw, &f)
	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", f.URL, nil)
	req.AddCookie(e.student)
	e.router.ServeHTTP(w, req)
	if w.Header().Get("X-Frame-Options") != "DENY" || !strings.Contains(w.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'") {
		t.Errorf("headers: %v", w.Header())
	}
}
