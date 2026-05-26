package main

import (
	"net/http"

	"github.com/saniak-hub/chirpy/internal/auth"
)

func (cfg *apiConfig) validateUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, err := auth.GetBearerToken(w.Header())
		if err != nil {
			respondWithError(w, 500, "Internal server error")
			return
		}
		_, err := auth.ValidateJWT(token, cfg.secret)
		if err != nil {
			respondWithError(w, 500, "Internal server error")
			return
		}
		next(w, r)
	})
}
