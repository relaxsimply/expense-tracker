package domain

import (
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("not found")

type ValidationError struct {
	Message string
	Field   string
}

func (err ValidationError) Error() string {
	return fmt.Sprintf("Поле: %s:Ошибка %s: ", err.Message, err.Field)

}
