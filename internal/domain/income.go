package domain

import (
	"strings"
	"time"
)

type Income struct {
	BaseTransaction
	Source string `json:"source"`
}

func NewIncome(id int, amount Money, note string, date time.Time, source string) (*Income, error) {
	if err := validBase(amount, note, date); err != nil {
		return nil, err
	}
	source = strings.TrimSpace(source)
	if source == "" {
		return nil, ValidationError{Field: "source", Message: "Пустое поле source"}
	}

	return &Income{
		BaseTransaction: BaseTransaction{ID: id, Amount: amount, Date: date, Note: note},
		Source:          source,
	}, nil
}

func (i *Income) Kind() Kind {
	return KindIncome
}

func (i *Income) SignedAmount() Money {
	return i.Amount
}
