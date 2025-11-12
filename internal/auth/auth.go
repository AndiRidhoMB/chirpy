package auth

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/alexedwards/argon2id"
)


func HashPassword(password string) (string, error) {
	return argon2id.CreateHash(password, argon2id.DefaultParams)
}


func CheckPasswordHash(password, hash string) (bool, error) {
	return argon2id.ComparePasswordAndHash(password, hash)
}


func GetAPIKey(headers http.Header) (string, error) {
	prefix := "ApiKey "

	apiKeyHeader := headers.Get("Authorization")
	if strings.HasPrefix(apiKeyHeader, prefix) == true {
			return strings.TrimSpace(strings.TrimPrefix(apiKeyHeader, prefix)), nil
		}
	return "", fmt.Errorf("API key not found")
}