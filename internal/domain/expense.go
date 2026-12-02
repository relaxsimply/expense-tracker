package domain

import (
	"time"
)

type Expense struct {
	ID       int       `json:"id"`
	Amount   Money     `json:"amount"`
	Category Category  `json:"category"`
	Note     string    `json:"note"`
	Date     time.Time `json:"date"`
}
