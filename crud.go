package main

import (
	"encoding/json"
	"time"
)

func createUser(w http.ResponeWriter, r *http.Request) {
	type reqdata struct {
		Email string `json:"email"`
	}

	reqd := reqdata{}
	if err := json.NewDecoder(r.Body).Decode(&reqd); err != nil {
		respondError(w, 400, err.Error())
		return
	}

	type respData struct {
		ID        string    `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdateAt  time.Time `json:"updated_at"`
		Email     string    `json:"email"`
	}

}
