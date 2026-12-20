// Package list exposes endpoints to manage task lists.
// a user may have multiple lists of task
package list

import (
	"time"

	"github.com/google/uuid"
)

type List struct {
	ID        uuid.UUID `db:"id"`
	Label     string    `db:"label"`
	OwnerID   uuid.UUID `db:"owner_id"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

type ListCreate struct {
	Label   string    `json:"label"`
	OwnerID uuid.UUID `json:"owner_id"`
}

func (lc ListCreate) AsList() List {
	return List{
		ID:        uuid.New(),
		Label:     lc.Label,
		OwnerID:   lc.OwnerID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}
