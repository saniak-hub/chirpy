package auth

import (
	"errors"
	"net/http"
)

func GetBearerToken(headers http.Header) (string, error) {
	Authorization, exists := headers["Authorization"]
	if !exists {
		return "", errors.New("Bearer Token not found")
	}
	return Authorization[7:], nil
}
