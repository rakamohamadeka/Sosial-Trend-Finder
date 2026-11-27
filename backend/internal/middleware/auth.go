package middleware

import (
	"fmt"
	"strings"
	"time"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
)

// Kunci untuk c.Locals.
const (
	CtxUserID = "userID"
	CtxEmail  = "email"
)

type Claims struct {
	Email string `json:"email"`
	jwt.RegisteredClaims
}

type Auth struct {
	keys   keyfunc.Keyfunc
	issuer string
}

func NewAuth(jwksURL, issuer string) (*Auth, error) {
	k, err := keyfunc.NewDefault([]string{jwksURL})
	if err != nil {
		return nil, fmt.Errorf("gagal memuat JWKS: %w", err)
	}
	return &Auth{keys: k, issuer: issuer}, nil
}

// Require menolak request tanpa token Supabase yang valid.
func (a *Auth) Require() func(fiber.Ctx) error {
	return func(c fiber.Ctx) error {
		parts := strings.SplitN(c.Get("Authorization"), " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || parts[1] == "" {
			return unauthorized(c, "missing or malformed authorization header")
		}

		claims := &Claims{}
		token, err := jwt.ParseWithClaims(parts[1], claims, a.keys.Keyfunc,
			jwt.WithValidMethods([]string{"ES256", "RS256"}),
			jwt.WithIssuer(a.issuer),
			jwt.WithAudience("authenticated"),
			jwt.WithExpirationRequired(),
			jwt.WithLeeway(5*time.Second),
		)
		if err != nil || !token.Valid {
			return unauthorized(c, "invalid or expired token")
		}

		sub, err := claims.GetSubject()
		if err != nil || sub == "" {
			return unauthorized(c, "invalid token subject")
		}

		c.Locals(CtxUserID, sub)
		c.Locals(CtxEmail, claims.Email)
		return c.Next()
	}
}

func unauthorized(c fiber.Ctx, msg string) error {
	return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
		"error": fiber.Map{
			"code":    "unauthorized",
			"message": msg,
		},
	})
}