package jwt

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v5"
)

func TestTokenUsesStandardSubjectForUsername(t *testing.T) {
	claims, err := DefaultJWT().CreateClaims(BaseClaims{ID: 7, Sub: "operator"})
	if err != nil {
		t.Fatal(err)
	}
	token, err := DefaultJWT().CreateToken(claims)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := DefaultJWT().ParseToken(token)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.BaseClaims.ID != 7 || parsed.Subject != "operator" {
		t.Fatalf("parsed claims=%#v", parsed)
	}
	payload, err := json.Marshal(claims)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(payload), `"sub":"operator"`) || strings.Contains(string(payload), `"username"`) {
		t.Fatalf("claims must use only the standard subject for username: %s", payload)
	}
}

func TestTokenRecordsIssuerSource(t *testing.T) {
	claims, err := DefaultJWT().CreateClaims(BaseClaims{ID: 7, Sub: "operator"})
	if err != nil {
		t.Fatal(err)
	}
	if claims.Source != TokenSourceNCP {
		t.Fatalf("claims source=%q", claims.Source)
	}
	token, err := DefaultJWT().CreateToken(claims)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := DefaultJWT().ParseToken(token)
	if err != nil {
		t.Fatal(err)
	}
	if !parsed.IsNCPIssued() {
		t.Fatalf("parsed claims=%#v", parsed)
	}
}

func TestParseTokenRequiresExpiration(t *testing.T) {
	claims := CustomClaims{
		BaseClaims: BaseClaims{ID: 7, Sub: "operator"},
		RegisteredClaims: jwtlib.RegisteredClaims{
			IssuedAt: jwtlib.NewNumericDate(time.Now()),
		},
	}
	token, err := DefaultJWT().CreateToken(claims)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := DefaultJWT().ParseToken(token); err == nil {
		t.Fatal("token without expiration was accepted")
	}
}

func TestParseTokenUsesStandardSubject(t *testing.T) {
	claims := CustomClaims{
		BaseClaims: BaseClaims{ID: 1},
		RegisteredClaims: jwtlib.RegisteredClaims{
			Subject:   "admin",
			ExpiresAt: jwtlib.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
	token, err := DefaultJWT().CreateToken(claims)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := DefaultJWT().ParseToken(token)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Subject != "admin" {
		t.Fatalf("parsed identity=%#v", parsed)
	}
}
