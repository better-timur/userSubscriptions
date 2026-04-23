package repository

import (
	"context"
	"github.com/better-timur/userSubscriptions/internal/domain"
	"sync"

	"github.com/google/uuid"
)

type InMemoryRepository struct {
	storage map[string]domain.Subscription
	mu      *sync.RWMutex
}

func NewInMemoryRepository() *InMemoryRepository {
	return &InMemoryRepository{
		storage: make(map[string]domain.Subscription),
		mu:      &sync.RWMutex{},
	}
}

func (r *InMemoryRepository) Create(_ context.Context, sub domain.Subscription) (domain.Subscription, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	sub.ID = uuid.New().String()
	r.storage[sub.ID] = sub

	return sub, nil
}
func (r *InMemoryRepository) GetByID(_ context.Context, id string) (domain.Subscription, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	sub, ok := r.storage[id]
	if !ok {
		return domain.Subscription{}, domain.ErrSubNotFound
	}

	return sub, nil
}
func (r *InMemoryRepository) List(_ context.Context) ([]domain.Subscription, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	subs := make([]domain.Subscription, 0, len(r.storage))
	for _, sub := range r.storage {
		subs = append(subs, sub)
	}

	return subs, nil
}
func (r *InMemoryRepository) Update(_ context.Context, sub domain.Subscription) (domain.Subscription, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if found, ok := r.storage[sub.ID]; !ok {
		return found, domain.ErrSubNotFound
	}
	r.storage[sub.ID] = sub

	return sub, nil
}
func (r *InMemoryRepository) Delete(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.storage[id]; !ok {
		return domain.ErrSubNotFound
	}
	delete(r.storage, id)

	return nil
}
