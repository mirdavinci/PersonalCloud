package usecase

import (
	"context"
	"io"
	"personal-cloud-clean/domain"
)

type UserRepository interface {
	FindByName(ctx context.Context, username string) (*domain.User, error)
	Create(ctx context.Context, user *domain.User) error
}

type FileRepository interface {
	Save(ctx context.Context, username, filename string, data io.Reader) error
	List(ctx context.Context, username string) ([]string, error)
	Get(ctx context.Context, username, filename string) (string, error)
}

type CacheRepository interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key string, value interface{}, expirationInSeconds int) error
	Delete(ctx context.Context, key string) error
}
