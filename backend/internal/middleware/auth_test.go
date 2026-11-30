package middleware

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
)

// JWKS lokal dan token buatan sendiri, tanpa menyentuh Supabase.
func TestAuthRequire(t *testing.T) {
	newKey := func() *ecdsa.PrivateKey {
		k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		return k
	}
	key, otherKey := newKey(), newKey()

	pub, err := key.PublicKey.Bytes() // 0x04 || X || Y
	if err != nil {
		t.Fatal(err)
	}
	b64 := base64.RawURLEncoding.EncodeToString
	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, `{"keys":[{"kty":"EC","crv":"P-256","kid":"k1","alg":"ES256","x":%q,"y":%q}]}`,
			b64(pub[1:33]), b64(pub[33:]))
	}))
	defer jwks.Close()

	const issuer = "https://example.test/auth/v1"
	auth, err := NewAuth(jwks.URL, issuer)
	if err != nil {
		t.Fatal(err)
	}
	app := fiber.New()
	app.Get("/", auth.Require(), func(c fiber.Ctx) error {
		userID, _ := c.Locals(CtxUserID).(string)
		return c.SendString(userID)
	})

	sign := func(method jwt.SigningMethod, signKey any, change func(jwt.MapClaims)) string {
		claims := jwt.MapClaims{
			"sub": "user-a", "iss": issuer, "aud": "authenticated",
			"exp": time.Now().Add(time.Hour).Unix(),
		}
		change(claims)
		token := jwt.NewWithClaims(method, claims)
		token.Header["kid"] = "k1"
		s, err := token.SignedString(signKey)
		if err != nil {
			t.Fatal(err)
		}
		return "Bearer " + s
	}
	es := func(change func(jwt.MapClaims)) string { return sign(jwt.SigningMethodES256, key, change) }
	same := func(jwt.MapClaims) {}

	tests := []struct {
		name, header string
		want         int
	}{
		{"valid", es(same), 200},
		{"tanpa header", "", 401},
		{"bukan jwt", "Bearer abc", 401},
		{"kedaluwarsa", es(func(c jwt.MapClaims) { c["exp"] = time.Now().Add(-time.Hour).Unix() }), 401},
		{"tanpa exp", es(func(c jwt.MapClaims) { delete(c, "exp") }), 401},
		{"issuer salah", es(func(c jwt.MapClaims) { c["iss"] = "https://jahat.test" }), 401},
		{"audience salah", es(func(c jwt.MapClaims) { c["aud"] = "anon" }), 401},
		{"tanpa sub", es(func(c jwt.MapClaims) { delete(c, "sub") }), 401},
		{"kunci lain", sign(jwt.SigningMethodES256, otherKey, same), 401},
		{"algoritma HS256", sign(jwt.SigningMethodHS256, []byte("rahasia"), same), 401},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/", nil)
			if tt.header != "" {
				req.Header.Set("Authorization", tt.header)
			}
			res, err := app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			if res.StatusCode != tt.want {
				t.Fatalf("status %d, ingin %d", res.StatusCode, tt.want)
			}
			if body, _ := io.ReadAll(res.Body); tt.want == 200 && string(body) != "user-a" {
				t.Errorf("user id = %q", body)
			}
		})
	}
}
