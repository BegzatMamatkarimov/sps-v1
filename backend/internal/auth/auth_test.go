package auth

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var secret = []byte("test-secret")

func TestPasswordRoundTrip(t *testing.T) {
	h, err := HashPassword("demo1234")
	if err != nil {
		t.Fatal(err)
	}
	if h == "demo1234" {
		t.Fatal("hash equals the password")
	}
	if !CheckPassword(h, "demo1234") {
		t.Fatal("correct password rejected")
	}
	if CheckPassword(h, "wrong") {
		t.Fatal("wrong password accepted")
	}
}

func TestTokenRoundTrip(t *testing.T) {
	tok, err := IssueToken(secret, "u-1", RoleAdvisor, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	a, err := ParseToken(secret, tok)
	if err != nil {
		t.Fatal(err)
	}
	if a.UserID != "u-1" || a.Role != RoleAdvisor {
		t.Fatalf("got %+v", a)
	}
}

func TestParseTokenRejects(t *testing.T) {
	good, _ := IssueToken(secret, "u-1", RoleStudent, time.Hour)
	expired, _ := IssueToken(secret, "u-1", RoleStudent, -time.Minute)
	other, _ := IssueToken([]byte("another"), "u-1", RoleStudent, time.Hour)
	badRole, _ := IssueToken(secret, "u-1", Role("ROOT"), time.Hour)
	noSub, _ := IssueToken(secret, "", RoleStudent, time.Hour)

	parts := strings.Split(good, ".")
	tampered := parts[0] + "." + parts[1] + "x." + parts[2]

	none, err := jwt.NewWithClaims(jwt.SigningMethodNone, claims{
		Role:             RoleDean,
		RegisteredClaims: jwt.RegisteredClaims{Subject: "u-1", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))},
	}).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatal(err)
	}
	hs512, _ := jwt.NewWithClaims(jwt.SigningMethodHS512, claims{
		Role:             RoleDean,
		RegisteredClaims: jwt.RegisteredClaims{Subject: "u-1", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))},
	}).SignedString(secret)

	cases := map[string]string{
		"expired": expired, "wrong secret": other, "tampered": tampered, "alg none": none,
		"other hmac alg": hs512, "unknown role": badRole, "empty subject": noSub, "garbage": "not.a.jwt", "empty": "",
	}
	for name, tok := range cases {
		if _, err := ParseToken(secret, tok); err == nil {
			t.Errorf("%s: token accepted", name)
		}
	}
}
