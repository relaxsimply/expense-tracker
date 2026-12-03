package domain

import (
	"strings"
	"time"
)

type Cashback struct {
	BaseTransaction
	Source    string `json:"source"`
	ExpenseID int    `json:"expense_id"`
}

func NewCashback(id int, amount Money, date time.Time, note string, source string, expenseID int) (*Cashback, error) {
	if err := validBase(amount, note, date); err != nil {
		return nil, err
	}
	source = strings.TrimSpace(source)
	if source == "" {
		return nil, ValidationError{Field: "source", Message: "Пустое поле source"}
	}
	if expenseID < 0 {
		return nil, ValidationError{Field: "expense_id", Message: "ID < 0"}
	}
	return &Cashback{
		BaseTransaction: BaseTransaction{ID: id, Amount: amount, Date: date, Note: note},
		Source:          source,
		ExpenseID:       expenseID,
	}, nil
}

func (k *Cashback) Kind() Kind {
	return KindCashback
}

func (k *Cashback) SignedAmount() Money {
	return k.Amount

}
