package models

import "time"

type Subscription struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Price     float64   `json:"price"`
	StartDate time.Time `json:"date"`
	EndDate   time.Time `json:",omitempty"`
}
