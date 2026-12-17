// Package task exposes endpoints to manage tasks.
// Task belong to a list
package task

import (
	"time"

	"github.com/google/uuid"
)

type Task struct {
	ID        uuid.UUID  `db:"id" json:"-"`
	ListID    uuid.UUID  `db:"list_id" json:"list_id"`
	Name      string     `db:"name" json:"name"`
	Details   string     `db:"details" json:"details"`
	CreatedAt time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt time.Time  `db:"updated_at" json:"updated_at"`
	DueDate   *time.Time `db:"due_date" json:"due_date"`
	IsStarred bool       `db:"is_starred" json:"is_starred"`
}

type newTask struct {
	ListID    uuid.UUID  `json:"list_id"`
	Name      string     `json:"name"`
	Details   string     `json:"details"`
	DueDate   *time.Time `json:"due_date"`
	IsStarred bool       `db:"is_starred"`
}

func (n newTask) AsTask() Task {
	return Task{
		ID:        uuid.New(),
		ListID:    n.ListID,
		Name:      n.Name,
		Details:   n.Details,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		DueDate:   n.DueDate,
		IsStarred: false,
	}
}
