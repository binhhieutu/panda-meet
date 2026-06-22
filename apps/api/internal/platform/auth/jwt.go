package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var ErrInvalidToken = errors.New("invalid access token")

type TokenSubject struct {
	UserID      string
	WorkspaceID string
	Email       string
}

type AccessClaims struct {
	UserID      string `json:"uid"`
	WorkspaceID string `json:"wid"`
	Email       string `json:"email"`
	jwt.RegisteredClaims
}

type TokenMaker struct {
	secret []byte
	issuer string
	now    func() time.Time
}

func NewTokenMaker(secret string, issuer string) (*TokenMaker, error) {
	if len(secret) < 32 {
		return nil, errors.New("jwt secret must be at least 32 characters")
	}
	return &TokenMaker{
		secret: []byte(secret),
		issuer: issuer,
		now:    time.Now,
	}, nil
}

func (m *TokenMaker) IssueAccessToken(subject TokenSubject, ttl time.Duration) (string, error) {
	if subject.UserID == "" || subject.WorkspaceID == "" || subject.Email == "" {
		return "", errors.New("token subject fields must not be empty")
	}
	issuedAt := m.now().UTC()
	claims := AccessClaims{
		UserID:      subject.UserID,
		WorkspaceID: subject.WorkspaceID,
		Email:       subject.Email,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    m.issuer,
			Subject:   subject.UserID,
			IssuedAt:  jwt.NewNumericDate(issuedAt),
			ExpiresAt: jwt.NewNumericDate(issuedAt.Add(ttl)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
}

func (m *TokenMaker) VerifyAccessToken(raw string) (AccessClaims, error) {
	claims := &AccessClaims{}
	token, err := jwt.ParseWithClaims(raw, claims, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, ErrInvalidToken
		}
		return m.secret, nil
	}, jwt.WithIssuer(m.issuer), jwt.WithExpirationRequired(), jwt.WithTimeFunc(func() time.Time {
		return m.now().UTC()
	}))
	if err != nil {
		return AccessClaims{}, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}
	if !token.Valid {
		return AccessClaims{}, ErrInvalidToken
	}
	if err := claims.validate(); err != nil {
		return AccessClaims{}, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}
	return *claims, nil
}

func (c AccessClaims) validate() error {
	if c.UserID == "" {
		return errors.New("user id claim is required")
	}
	if c.WorkspaceID == "" {
		return errors.New("workspace id claim is required")
	}
	if c.Email == "" {
		return errors.New("email claim is required")
	}
	if c.Subject != c.UserID {
		return errors.New("subject must match user id")
	}
	return nil
}
