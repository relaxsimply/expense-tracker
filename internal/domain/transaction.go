package domain

import (
	"time"
)

type BaseTransaction struct {
	ID     int       `json:"id"`
	Amount Money     `json:"amount"`
	Date   time.Time `json:"date"`
	Note   string    `json:"note"`
}
