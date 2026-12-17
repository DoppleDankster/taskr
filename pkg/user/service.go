package user

import (
	"context"

	"github.com/google/uuid"
)

// Service holds the business logic, it's the interface
// between the handlers and the services like the email service
// and the database
type Service struct {
	db Store
}

func NewService(s Store) Service {
	return Service{db: s}
}

func (s Service) create(ctx context.Context, u newUser) (User, error) {
	return User{}, nil
}

func (s Service) delete(ctx context.Context, id uuid.UUID) error {
	return nil
}
