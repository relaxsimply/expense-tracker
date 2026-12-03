package storage

import (
	"fmt"
	"slices"

	"github.com/relaxsimply/expense-tracker/internal/domain"
)

type MemoryStorage struct {
	counterNextID  int
	mapTransaction map[int]domain.Transaction
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		counterNextID:  0,
		mapTransaction: make(map[int]domain.Transaction),
	}
}

func (m *MemoryStorage) NextID() int {
	m.counterNextID += 1
	return m.counterNextID
}

func (m *MemoryStorage) Save(t domain.Transaction) error {
	if t == nil {
		return fmt.Errorf("save: %w", domain.ValidationError{Field: "ID", Message: "не удалось сохранить"})
	}
	m.mapTransaction[t.Base().ID] = t
	return nil
}

func (m *MemoryStorage) Get(id int) (domain.Transaction, error) {
	if _, ok := m.mapTransaction[id]; !ok {
		return nil, fmt.Errorf("get: ID - %d: %w", id, domain.ErrNotFound)
	}
	return m.mapTransaction[id], nil
}

func (m *MemoryStorage) Delete(id int) error {
	if _, ok := m.mapTransaction[id]; !ok {
		return fmt.Errorf("delete: ID - %d: %w", id, domain.ErrNotFound)
	}
	delete(m.mapTransaction, id)
	return nil
}

func (m *MemoryStorage) List() []domain.Transaction {
	arr := make([]domain.Transaction, 0, len(m.mapTransaction))

	for _, value := range m.mapTransaction {
		arr = append(arr, value)
	}

	slices.SortFunc(arr, func(a, b domain.Transaction) int {
		if a.Base().ID < b.Base().ID {
			return -1
		}
		if a.Base().ID > b.Base().ID {
			return 1
		}
		return 0
	})

	return arr

}

var _ Storage = (*MemoryStorage)(nil)
