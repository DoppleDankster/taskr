// Package user implements the endpoints to manage app users
// they are expected to login using their email and in exchange
// receive a MagicLink with a token
package user

import "github.com/google/uuid"

type User struct {
	ID       uuid.UUID
	Username string
	Email    string
}

type newUser struct {
	Username string `json:"username"`
	Email    string `json:"email"`
}
