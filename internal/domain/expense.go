package domain

import (
	"time"
	"unicode/utf8"
)

type Expense struct {
	ID       int       `json:"id"`
	Amount   Money     `json:"amount"`
	Category Category  `json:"category"`
	Note     string    `json:"note"`
	Date     time.Time `json:"date"`
}

func New(id int, amount Money, category Category, note string, date time.Time) (*Expense, error) {
	if amount <= 0 {
		return nil, ValidationError{Field: "amount", Message: "сумма должна быть положительной"}
	}
	if !category.IsValid() {
		return nil, ValidationError{Field: "category", Message: "неверная категория"}
	}
	if utf8.RuneCountInString(note) > 200 {
		return nil, ValidationError{Field: "note", Message: "длина сообщения > 200 символов"}
	}
	if date.IsZero() {
		return nil, ValidationError{Field: "date", Message: "дата не указана"}
	}

	return &Expense{
		ID:       id,
		Amount:   amount,
		Category: category,
		Note:     note,
		Date:     date,
	}, nil

}
