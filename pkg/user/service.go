package user

import (
	"context"

	"github.com/google/uuid"
)

// Service holds the business logic, it's the interface
// between the handlers and the services like the email service
// and the database
type Service struct {
	db database
}

func NewService(s database) Service {
	return Service{db: s}
}

func (s Service) create(ctx context.Context, u newUser) (User, error) {
	return s.db.create(ctx, u.AsUser())
}

func (s Service) delete(ctx context.Context, userID uuid.UUID) error {
	return s.db.delete(ctx, userID)
}

func (s Service) get(ctx context.Context, userID uuid.UUID) (User, error) {
	return s.db.GetByID(ctx, userID)
}

func (s Service) list(ctx context.Context, id uuid.UUID) ([]User, error) {
	return s.db.List(ctx)
}
