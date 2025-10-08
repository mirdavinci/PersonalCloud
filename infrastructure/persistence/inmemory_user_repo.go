package persistence

import (
	"context"
	"fmt"
	"personal-cloud-clean/domain"
	"sync"
)

type InMemoryUserRepo struct {
	mu    sync.RWMutex
	users map[string]*domain.User
}

func NewInMemoryUserRepo() *InMemoryUserRepo {
	return &InMemoryUserRepo{
		users: make(map[string]*domain.User),
	}
}

func (r *InMemoryUserRepo) FindByName(ctx context.Context, username string) (*domain.User, error) {

	r.mu.RLock()
	defer r.mu.RUnlock()
	user, ok := r.users[username]
	if !ok {
		return nil, fmt.Errorf("user not found")
	}
	return user, nil
}
