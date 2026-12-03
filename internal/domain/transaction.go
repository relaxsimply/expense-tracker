package domain

import (
	"time"
	"unicode/utf8"
)

type BaseTransaction struct {
	ID     int       `json:"id"`
	Amount Money     `json:"amount"`
	Date   time.Time `json:"date"`
	Note   string    `json:"note"`
}

func validBase(amount Money, note string, date time.Time) error {
	if amount <= 0 {
		return ValidationError{Field: "amount", Message: "сумма должна быть положительной"}
	}
	if utf8.RuneCountInString(note) > 200 {
		return ValidationError{Field: "note", Message: "длина сообщения > 200 символов"}
	}
	if date.IsZero() {
		return ValidationError{Field: "date", Message: "дата не указана"}
	}
	return nil
}

type Transaction interface {
	Base() BaseTransaction // возвращает общую часть
	Kind() Kind            //вид записи
	SignedAmount() Money   //сумма со знаком влияние на баланс
}

func (b BaseTransaction) Base() BaseTransaction {
	return BaseTransaction{
		ID:     b.ID,
		Amount: b.Amount,
		Date:   b.Date,
		Note:   b.Note,
	}
}

//
