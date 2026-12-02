package domain

import (
	"time"
	"unicode/utf8"
)

type Expense struct {
	BaseTransaction
	Category Category `json:"category"`
}

func NewExpense(id int, amount Money, category Category, note string, date time.Time) (*Expense, error) {
	if !category.IsValid() {
		return nil, ValidationError{Field: "category", Message: "неверная категория"}
	}
	if amount <= 0 {
		return nil, ValidationError{Field: "amount", Message: "сумма должна быть положительной"}
	}
	if utf8.RuneCountInString(note) > 200 {
		return nil, ValidationError{Field: "note", Message: "длина сообщения > 200 символов"}
	}
	if date.IsZero() {
		return nil, ValidationError{Field: "date", Message: "дата не указана"}
	}

	return &Expense{
		BaseTransaction: BaseTransaction{ID: id, Amount: amount, Note: note, Date: date},
		Category:        category,
	}, nil

}
