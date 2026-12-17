// Package list exposes endpoints to manage task lists.
// a user may have multiple lists of task
package list

import (
	"time"

	"github.com/google/uuid"
)

type List struct {
	ID        uuid.UUID  `db:"id"`
	Label     string     `db:"label"`
	OwnerID   uuid.UUID  `db:"owner_id"`
	CreatedAt time.Time  `db:"created_at"`
	UpdatedAt time.Time  `db:"updated_at"`
	DeletedAt *time.Time `db:"deleted_at"`
}
