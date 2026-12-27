package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	jwtIssuer      = "tracknode"
	minJWTSecretLn = 32
)

// JWTAccessTokens implementa AccessTokens com HS256. Só HS256 é aceito na validação
// (nada de "alg: none" nem troca de algoritmo).
type JWTAccessTokens struct {
	secret []byte
	now    func() time.Time
}

func NewJWTAccessTokens(secret []byte) (*JWTAccessTokens, error) {
	if len(secret) < minJWTSecretLn {
		return nil, fmt.Errorf("a chave de assinatura precisa de pelo menos %d bytes", minJWTSecretLn)
	}
	return &JWTAccessTokens{secret: secret, now: func() time.Time { return time.Now().UTC() }}, nil
}

type accessClaims struct {
	Role    string `json:"role"`
	Company string `json:"company,omitempty"`
	jwt.RegisteredClaims
}

func (j *JWTAccessTokens) Issue(c Claims, ttl time.Duration) (string, time.Time, error) {
	now := j.now()
	exp := now.Add(ttl)
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims{
		Role: string(c.Role), Company: c.CompanyID,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer: jwtIssuer, Subject: c.UserID, IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(exp),
		},
	})
	signed, err := tok.SignedString(j.secret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("assinar access token: %w", err)
	}
	return signed, exp, nil
}

func (j *JWTAccessTokens) Parse(token string) (Claims, error) {
	var ac accessClaims
	_, err := jwt.ParseWithClaims(token, &ac, func(*jwt.Token) (any, error) { return j.secret, nil },
		jwt.WithValidMethods([]string{"HS256"}), jwt.WithIssuer(jwtIssuer), jwt.WithExpirationRequired(), jwt.WithTimeFunc(j.now))
	if err != nil {
		return Claims{}, errors.Join(ErrInvalidToken, err)
	}
	return Claims{UserID: ac.Subject, CompanyID: ac.Company, Role: Role(ac.Role)}, nil
}
