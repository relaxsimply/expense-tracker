package storage

import "github.com/relaxsimply/expense-tracker/internal/domain"

type Storage interface {
	NextID() int
	Save(t domain.Transaction) error
	Get(id int) (domain.Transaction, error)
	List() []domain.Transaction
	Delete(id int) error
}
