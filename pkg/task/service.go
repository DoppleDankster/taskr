package task

import (
	"context"

	"github.com/google/uuid"
)

type Service struct {
	db database
}

func NewService(s database) Service {
	return Service{db: s}
}

func (s Service) List(ctx context.Context, listID uuid.UUID) ([]Task, error) {
	return s.db.list(ctx, listID)
}

func (s Service) Get(ctx context.Context, listID uuid.UUID, taskID uuid.UUID) (Task, error) {
	return s.db.get(ctx, listID, taskID)
}

func (s Service) Delete(ctx context.Context, listID uuid.UUID, taskID uuid.UUID) error {
	return s.db.delete(ctx, listID, taskID)
}

func (s Service) Create(ctx context.Context, t Task) (Task, error) {
	return s.db.create(ctx, t)
}
