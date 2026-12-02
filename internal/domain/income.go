package domain

import (
	"time"
	"unicode/utf8"
)

type Income struct {
	BaseTransaction
	Source string `json:"source"`
}

func NewIncome(id int, amount Money, note string, date time.Time, source string) (*Income, error) {
	if err := validBase(amount, note, date); err != nil {
		return nil, err
	}
	if utf8.RuneCountInString(source) == 0 {
		return nil, ValidationError{Field: "source", Message: "Пуст ое поле source"}
	}

	return &Income{
		BaseTransaction: BaseTransaction{ID: id, Amount: amount, Date: date, Note: note},
		Source:          source,
	}, nil
}
