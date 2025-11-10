package auth

import (
	"fmt"
	"time"
	"net/http"
	"strings"
	"crypto/rand"
	"encoding/hex"

	"github.com/google/uuid"
	"github.com/golang-jwt/jwt/v5"
)


func MakeJWT(userID uuid.UUID, tokenSecret string, expiresIn time.Duration) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Issuer		:	"chirpy",
		Subject		:	userID.String(),
		IssuedAt	:	jwt.NewNumericDate(time.Now().UTC()),
		ExpiresAt	:	jwt.NewNumericDate(time.Now().UTC().Add(expiresIn)),
	})

	return token.SignedString([]byte(tokenSecret))
}


func ValidateJWT(tokenString, tokenSecret string) (uuid.UUID, error) {
	claims := &jwt.RegisteredClaims{}

	_, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
    return []byte(tokenSecret), nil})
	if err != nil {
		return uuid.UUID{}, err
	}

	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return uuid.UUID{}, err
	}
	return userID, nil
}


func GetBearerToken(headers http.Header) (string, error) {
	prefix := "Bearer "

	tokenHeader := headers.Get("Authorization")
	if strings.HasPrefix(tokenHeader, prefix) == true {
			return strings.TrimSpace(strings.TrimPrefix(tokenHeader, prefix)), nil
		}
	return "", fmt.Errorf("token not found")
}


func MakeRefreshToken() (string, error) {
	key := make([]byte, 32)
	_, err := rand.Read(key)
	if err != nil {
		return "", err
	}

	encodedString := hex.EncodeToString(key)
	return encodedString, nil
}