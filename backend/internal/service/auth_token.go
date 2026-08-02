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

type tokenClaims struct {
	UserID string `json:"userId"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	Exp    int64  `json:"exp"`
}

func createToken(secret string, expiration time.Duration, user domain.User) (string, error) {
	claims := tokenClaims{
		UserID: user.UserPK,
		Email:  user.Email,
		Role:   user.RoleCode,
		Exp:    time.Now().Add(expiration).Unix(),
	}

	header, err := encodeJSON(map[string]string{"alg": "HS256", "typ": "JWT"})
	if err != nil {
		return "", err
	}
	payload, err := encodeJSON(claims)
	if err != nil {
		return "", err
	}
	signingInput := header + "." + payload
	signature := signToken(secret, signingInput)
	return signingInput + "." + signature, nil
}

func parseToken(secret string, token string) (domain.AuthUser, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return domain.AuthUser{}, errors.New("invalid token")
	}

	expectedSignature := signToken(secret, parts[0]+"."+parts[1])
	if !hmac.Equal([]byte(expectedSignature), []byte(parts[2])) {
		return domain.AuthUser{}, errors.New("invalid token signature")
	}

	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return domain.AuthUser{}, err
	}

	var claims tokenClaims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return domain.AuthUser{}, err
	}
	if time.Now().Unix() > claims.Exp {
		return domain.AuthUser{}, errors.New("token expired")
	}

	return domain.AuthUser{
		UserID: claims.UserID,
		Email:  claims.Email,
		Role:   claims.Role,
	}, nil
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
