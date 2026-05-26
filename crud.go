package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/saniak-hub/chirpy/internal/auth"
	"github.com/saniak-hub/chirpy/internal/database"
)

func (cfg *apiConfig) createUser(w http.ResponseWriter, r *http.Request) {

	reqd := database.CreateUserParams{}
	if err := json.NewDecoder(r.Body).Decode(&reqd); err != nil {
		respondWithError(w, 400, err.Error())
		return
	}

	hashed_pwd, err := auth.HashPassword(reqd.Password)
	if err != nil {
		log.Fatal("Error hashing the password", err)
		return
	}
	reqd.Password = hashed_pwd

	user, err := cfg.db.CreateUser(r.Context(), reqd)
	if err != nil {
		log.Fatal("Error creating a user:", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(201)

	if err := json.NewEncoder(w).Encode(user); err != nil {
		log.Fatal("Error encoding data")
		return
	}
}

func (cfg *apiConfig) resetUsers(w http.ResponseWriter, r *http.Request) {
	if cfg.platform != "dev" {
		respondWithError(w, 403, "403 Forbidden")
	}
	if err := cfg.db.ResetUsers(r.Context()); err != nil {
		log.Fatal(err)
	}
}

func (cfg *apiConfig) createChirp(w http.ResponseWriter, r *http.Request) {
	data := database.CreateChirpParams{}
	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		fmt.Println("errors in decoding", data)
		respondWithError(w, 400, err.Error())
		return
	}
	if len(data.Body) > 140 {
		respondWithError(w, 400, "Chirp is too long")
		return
	}
	cleanString := cleanProfanity(data.Body)
	data.Body = cleanString
	chirp, err := cfg.db.CreateChirp(r.Context(), data)
	if err != nil {
		log.Fatal(err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(chirp); err != nil {
		log.Fatal("Error encoding data", err)
		return
	}
}

func (cfg *apiConfig) getChirps(w http.ResponseWriter, r *http.Request) {
	chirps, err := cfg.db.GetChirps(r.Context())
	if err != nil {
		log.Fatal(err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(chirps); err != nil {
		log.Fatal(err)
		return
	}
}

func (cfg *apiConfig) getChirp(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid uuid")
		return
	}

	chirp, err := cfg.db.GetChirp(r.Context(), id)
	if err != nil {
		respondWithError(w, 404, "Not found")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(chirp); err != nil {
		log.Fatal(err)
		return
	}
}

func (cfg *apiConfig) loginUser(w http.ResponseWriter, r *http.Request) {
	type requestData struct {
		Password         string        `json:"password"`
		Email            string        `json:"email"`
		ExpiresInSeconds time.Duration `json:"expires_in_second"`
	}

	reqData := requestData{}
	if err := json.NewDecoder(r.Body).Decode(&reqData); err != nil {
		respondWithError(w, 400, "Error parsing data")
		return
	}

	if reqData.ExpiresInSeconds == 0 || reqData.ExpiresInSeconds > 3600 {
		reqData.ExpiresInSeconds = 3600 * time.Second
	}

	user, err := cfg.db.GetUserByEmail(r.Context(), reqData.Email)
	if err != nil {
		respondWithError(w, 401, "Invalid credentials")
		return
	}
	ok, err := auth.CheckPasswordHash(reqData.Password, user.Password)
	if err != nil {
		respondWithError(w, 400, err.Error())
		return
	}
	if !ok {
		respondWithError(w, 401, "Invalid credentials")
		return
	}

	token, err := auth.MakeJWT(user.ID, cfg.secret, reqData.ExpiresInSeconds)
	if err != nil {
		respondWithError(w, 500, error.Error())
	}
	user.Token = token
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(user); err != nil {
		respondWithError(w, 500, "Internal Server error")
		return
	}
}
