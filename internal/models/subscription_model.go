package models

import (
	"database/sql"
	"errors"
	"time"
)

type Subscription struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Price     float64   `json:"price"`
	StartDate time.Time `json:"date"`
	EndDate   time.Time `json:",omitempty"`
}

func CreateSubscription(db *sql.DB) error {
	schema := `
		CREATE TABLE IF NOT EXISTS subscriptions (
		    id UUID serial PRIMARY KEY,
		    name TEXT NOT NULL DEFAULT "",
		    price REAL NOT NULL DEFAULT "",
		    startDate DATETIME DEFAULT 0,
		    endDate DATETIME DEFAULT 0,	
		)
`
	if _, err := db.Exec(schema); err != nil {
		return errors.New("Error creating subscription table")
	}
	return nil
}
