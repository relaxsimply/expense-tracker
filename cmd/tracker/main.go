package main

import (
	"fmt"

	"github.com/relaxsimply/expense-tracker/internal/domain"
)

func main() {
	fmt.Println(
		domain.Money(150050),
		domain.Money(5),
		domain.Money(100),
		domain.Money(0),
		domain.Money(-250),
		domain.Money(-5),
	)
}
