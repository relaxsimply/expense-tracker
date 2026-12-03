package main

import (
	"fmt"

	"github.com/relaxsimply/expense-tracker/internal/domain"
	"github.com/relaxsimply/expense-tracker/internal/storage"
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

	// Category
	fmt.Println(
		domain.CategoryFood,
		domain.CategoryTransport,
		domain.Category(0),
		domain.Category(99),
	)
	fmt.Println(
		domain.CategoryFood.IsValid(),
		domain.Category(0).IsValid(),
		domain.Category(99).IsValid(),
	)

	b := storage.NewMemoryStorage()
	fmt.Println(b.Get(2))
}
