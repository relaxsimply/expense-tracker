package domain

import (
	"time"
)

type Expense struct {
	BaseTransaction
	Category Category `json:"category"`
}

func NewExpense(id int, amount Money, category Category, note string, date time.Time) (*Expense, error) {
	if err := validBase(amount, note, date); err != nil {
		return nil, err
	}
	if !category.IsValid() {
		return nil, ValidationError{Field: "category", Message: "неверная категория"}
	}
	return &Expense{
		BaseTransaction: BaseTransaction{ID: id, Amount: amount, Note: note, Date: date},
		Category:        category,
	}, nil

}

func (e *Expense) Kind() Kind {
	return KindExpense
}

func (e *Expense) SignedAmount() Money {
	return -e.Amount
}
