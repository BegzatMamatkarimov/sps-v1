package httpx

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRateLimiterWindow(t *testing.T) {
	l := NewRateLimiter(2, time.Minute)
	now := time.Now()
	l.now = func() time.Time { return now }
	if !l.Allow("a") || !l.Allow("a") || l.Allow("a") {
		t.Fatal("expected two allowed then one rejected")
	}
	if !l.Allow("b") {
		t.Fatal("keys must be independent")
	}
	now = now.Add(61 * time.Second)
	if !l.Allow("a") {
		t.Fatal("window did not slide")
	}
}

type sample struct {
	Name  string `json:"name" validate:"required,max=5"`
	Age   int    `json:"age" validate:"gte=0,lte=150"`
	Email string `json:"email" validate:"omitempty,email"`
}

func decode(body string) (sample, error) {
	r := httptest.NewRequest("POST", "/", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	var s sample
	return s, Decode(httptest.NewRecorder(), r, &s)
}

func TestDecodeFieldCodes(t *testing.T) {
	cases := []struct {
		body  string
		field string
		code  string
	}{
		{`{"age":1}`, "name", "required"},
		{`{"name":"toolong","age":1}`, "name", "too_long"},
		{`{"name":"a","age":200}`, "age", "out_of_range"},
		{`{"name":"a","email":"x"}`, "email", "invalid"},
		{`{"name":`, "body", "invalid"},
		{`{"name":"a","zzz":1}`, "body", "invalid"},
		{`{"name":"a"} {"name":"b"}`, "body", "invalid"},
		{`{"name":"` + strings.Repeat("x", 2<<20) + `"}`, "body", "too_long"},
	}
	for _, c := range cases {
		_, err := decode(c.body)
		v, ok := err.(ErrValidation)
		if !ok || v.Fields[c.field] != c.code {
			t.Errorf("%s: got %v, want %s=%s", c.body, err, c.field, c.code)
		}
	}
	if s, err := decode(`{"name":"ok","age":3}`); err != nil || s.Name != "ok" {
		t.Fatalf("valid body rejected: %v", err)
	}
}

func TestRateLimiterForgetsExpiredKeys(t *testing.T) {
	l := NewRateLimiter(1, time.Minute)
	now := time.Now()
	l.now = func() time.Time { return now }
	for i := 0; i < sweepThreshold+10; i++ {
		l.Allow(fmt.Sprintf("ip-%d", i))
	}
	now = now.Add(2 * time.Minute)
	l.Allow("fresh")
	if n := len(l.hits); n > 2 {
		t.Fatalf("expired keys were not dropped: %d keys left", n)
	}
}

type pw struct {
	P string `json:"p" validate:"required,maxbytes=72"`
}

func TestMaxBytesCountsBytes(t *testing.T) {
	ok := strings.Repeat("a", 72)
	cyrillic := strings.Repeat("я", 37) // 74 bytes, 37 characters
	for body, wantErr := range map[string]bool{`{"p":"` + ok + `"}`: false, `{"p":"` + cyrillic + `"}`: true} {
		r := httptest.NewRequest("POST", "/", strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		var v pw
		err := Decode(httptest.NewRecorder(), r, &v)
		if (err != nil) != wantErr {
			t.Errorf("%.20s…: err=%v, want error=%v", body[6:], err, wantErr)
		}
		if err != nil && err.(ErrValidation).Fields["p"] != "too_long" {
			t.Errorf("code: %v", err)
		}
	}
}
