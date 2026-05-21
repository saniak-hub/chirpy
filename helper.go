package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
)

func respondWithError(w http.ResponseWriter, code int, msg string) {
	type resError struct {
		Error string `json:"error"`
	}
	reserr := resError{Error: msg}
	data, err := json.Marshal(reserr)
	if err != nil {
		log.Printf("Error marshalling JSON: %s", err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(data)
}

func respondWithJson(w http.ResponseWriter, code int, payload string) {
	type resJson struct {
		CleanedBody string `json:"cleaned_body"`
	}

	resjson := resJson{CleanedBody: payload}
	data, err := json.Marshal(resjson)

	if err != nil {
		log.Printf("Error marshalling JSON: %s", err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(data)
}

func cleanProfanity(s string) string {
	profanity := map[string]bool{
		"kerfuffle": true, "sharbert": true, "fornax": true,
	}
	cleanWords := []string{}
	words := strings.Fields(s)

	for _, word := range words {
		if profanity[strings.ToLower(word)] {
			cleanWords = append(cleanWords, "****")
		} else {
			cleanWords = append(cleanWords, word)
		}
	}
	return strings.Join(cleanWords, " ")

}
