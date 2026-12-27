package auth

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var testSecret = []byte("0123456789abcdef0123456789abcdef")

func newJWT(t *testing.T, now time.Time) *JWTAccessTokens {
	t.Helper()
	j, err := NewJWTAccessTokens(testSecret)
	if err != nil {
		t.Fatal(err)
	}
	j.now = func() time.Time { return now }
	return j
}

func TestJWTIdaEVolta(t *testing.T) {
	now := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	j := newJWT(t, now)
	tok, exp, err := j.Issue(Claims{UserID: "u1", CompanyID: emp, Role: RoleOperator}, 15*time.Minute)
	if err != nil || !exp.Equal(now.Add(15*time.Minute)) {
		t.Fatalf("exp=%v err=%v", exp, err)
	}
	c, err := j.Parse(tok)
	if err != nil || c.UserID != "u1" || c.Role != RoleOperator {
		t.Fatalf("c=%+v err=%v", c, err)
	}
}

func TestJWTRecusas(t *testing.T) {
	now := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	j := newJWT(t, now)
	good, _, _ := j.Issue(Claims{UserID: "u1", Role: RoleAdmin}, 15*time.Minute)

	forge := func(method jwt.SigningMethod, key any, claims accessClaims) string {
		s, err := jwt.NewWithClaims(method, claims).SignedString(key)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	valid := accessClaims{Role: "ADMIN", RegisteredClaims: jwt.RegisteredClaims{
		Issuer: jwtIssuer, Subject: "u1", ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour))}}

	tests := map[string]string{
		"expirado": func() string {
			later := newJWT(t, now.Add(16*time.Minute))
			return forge(jwt.SigningMethodHS256, later.secret, accessClaims{Role: "ADMIN", RegisteredClaims: jwt.RegisteredClaims{
				Issuer: jwtIssuer, Subject: "u1", ExpiresAt: jwt.NewNumericDate(now.Add(-time.Second))}})
		}(),
		"assinado com outra chave": forge(jwt.SigningMethodHS256, []byte("outra-chave-de-32-bytes-no-minimo!!"), valid),
		"algoritmo none":           forge(jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, valid),
		"HS512 (outro algoritmo)":  forge(jwt.SigningMethodHS512, testSecret, valid),
		"emissor errado":           forge(jwt.SigningMethodHS256, testSecret, accessClaims{Role: "ADMIN", RegisteredClaims: jwt.RegisteredClaims{Issuer: "outro", Subject: "u1", ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour))}}),
		"sem exp":                  forge(jwt.SigningMethodHS256, testSecret, accessClaims{Role: "ADMIN", RegisteredClaims: jwt.RegisteredClaims{Issuer: jwtIssuer, Subject: "u1"}}),
		"payload adulterado":       good[:strings.LastIndex(good, ".")-3] + "AAA" + good[strings.LastIndex(good, "."):],
		"lixo":                     "nao.e.jwt",
		"vazio":                    "",
	}
	for name, tok := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := j.Parse(tok); !errors.Is(err, ErrInvalidToken) {
				t.Fatalf("erro = %v, quero ErrInvalidToken", err)
			}
		})
	}
}

func TestJWTChaveCurtaERecusada(t *testing.T) {
	if _, err := NewJWTAccessTokens([]byte("curta")); err == nil {
		t.Fatal("chave de 5 bytes deveria ser recusada")
	}
}
