package auth

import (
	"time"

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