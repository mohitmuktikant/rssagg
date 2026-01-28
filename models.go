package main

import (
	"database/sql"

	"github.com/google/uuid"
	"github.com/mohitmuktikant/rssagg/internal/database"
)

type User struct {
	ID        uuid.NullUUID `json:"id"`
	CreatedAt sql.NullTime `json:"created_at"`
	UpdatedAt sql.NullTime `json:"updated_at"`
	Name      sql.NullString `json:"name"`
}

func databaseUserToUser(dbUser database.User) User {
	return User {
		ID: dbUser.ID,

	}
}