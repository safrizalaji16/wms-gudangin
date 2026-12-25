package service

import (
	"backend/domain"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

var errMissingJWTSecret = errors.New("JWT secret is not configured")

type tokenClaims struct {
	UserID       string `json:"userId"`
	Email        string `json:"email"`
	Role         string `json:"role"`
	TokenVersion int    `json:"ver"`
	IssuedAt     int64  `json:"iat"`
	ExpiresAt    int64  `json:"exp"`
}

func createToken(secret string, expiration time.Duration, user domain.User) (string, error) {
	if secret == "" {
		return "", errMissingJWTSecret
	}
	now := time.Now()
	header, err := encodeJSON(map[string]string{"alg": "HS256", "typ": "JWT"})
	if err != nil {
		return "", err
	}
	payload, err := encodeJSON(tokenClaims{
		UserID:       user.UserPK,
		Email:        user.Email,
		Role:         user.RoleCode,
		TokenVersion: user.TokenVersion,
		IssuedAt:     now.Unix(),
		ExpiresAt:    now.Add(expiration).Unix(),
	})
	if err != nil {
		return "", err
	}
	signingInput := header + "." + payload
	return signingInput + "." + signToken(secret, signingInput), nil
}

func parseToken(secret string, token string) (tokenClaims, error) {
	if secret == "" {
		return tokenClaims{}, errMissingJWTSecret
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return tokenClaims{}, errors.New("malformed token")
	}
	if !hmac.Equal([]byte(signToken(secret, parts[0]+"."+parts[1])), []byte(parts[2])) {
		return tokenClaims{}, errors.New("invalid token signature")
	}

	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return tokenClaims{}, err
	}
	var claims tokenClaims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return tokenClaims{}, err
	}
	if time.Now().Unix() >= claims.ExpiresAt {
		return tokenClaims{}, errors.New("token expired")
	}
	return claims, nil
}

func encodeJSON(value any) (string, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

func signToken(secret string, data string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(data))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
