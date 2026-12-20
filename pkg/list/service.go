package list

import (
	"context"

	"github.com/google/uuid"
)

type Service struct {
	db database
}

func NewService(db database) Service {
	return Service{db: db}
}

func (s Service) List(ctx context.Context, userID uuid.UUID) ([]List, error) {
	return s.db.list(ctx, userID)
}

func (s Service) Get(ctx context.Context, listID uuid.UUID) (List, error) {
	return s.db.get(ctx, listID)
}

func (s Service) Create(ctx context.Context, l List) (List, error) {
	return s.db.create(ctx, l)
}

func (s Service) Delete(ctx context.Context, listID uuid.UUID) error {
	return s.db.delete(ctx, listID)
}
