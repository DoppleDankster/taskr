package list

import (
	"context"

	sq "github.com/Masterminds/squirrel"
	"github.com/doppledankster/taskr/internal/store"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const tableName = "list"

var psql = sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

type Store struct {
	db store.DBTX
}

func NewStore(db store.DBTX) Store {
	return Store{db: db}
}

func (s *Store) GetByID(ctx context.Context, id uuid.UUID) (List, error) {
	query, args, err := psql.
		Select("id", "name", "created_at", "updated_at", "deleted_at").
		From(tableName).
		Where(sq.Eq{"id": id}).
		ToSql()
	if err != nil {
		return List{}, err
	}

	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return List{}, err
	}
	return pgx.CollectOneRow(rows, pgx.RowToStructByName[List])
}
