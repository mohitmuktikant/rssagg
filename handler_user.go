package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/mohitmuktikant/rssag/internal/database"
)

func (apiCfg *apiConfig) handlerCreateUser(w http.ResponseWriter, r *http.Request) {
	type parametes struct {
		Name string `json:"name"`
	}
	decoder := json.NewDecoder(r.Body)

	params := parametes{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Error parshing JSON: %v", err))
		return
	}

	user, err := apiCfg.DB.CreateUser(r.Context(), database.CreateUserParams{
		ID:        uuid.NullUUID{UUID: uuid.New(), Valid: true},
		CreatedAt: sql.NullTime{Time: time.Now().UTC(), Valid: true},
		UpdatedAt: sql.NullTime{Time: time.Now().UTC(), Valid: true},
		Name:      sql.NullString{String: params.Name, Valid: true},
	})
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Coundn't create user: %v", err))
		return
	}

	respondWithJSON(w, 200, user)
}
