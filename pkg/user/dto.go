// Package user implements the endpoints to manage app users
// they are expected to login using their email and in exchange
// receive a MagicLink with a token
package user

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID        uuid.UUID `db:"id" json:"-"`
	Username  string    `db:"username" json:"username"`
	Email     string    `db:"email" json:"email"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}

type newUser struct {
	Username string `json:"username"`
	Email    string `json:"email"`
}

func (n newUser) AsTask() User {
	return User{
		ID:        uuid.New(),
		Username:  n.Username,
		Email:     n.Email,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}
