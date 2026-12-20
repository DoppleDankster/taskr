package list

import (
	"context"
	"errors"
	"strings"

	sq "github.com/Masterminds/squirrel"
	"github.com/doppledankster/taskr/internal/store"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const (
	tableName         = "lists"
	pgUniqueViolation = "23505"
)

var (
	psql         = sq.StatementBuilder.PlaceholderFormat(sq.Dollar)
	allCols      = []string{"id", "owner_id", "label", "created_at", "updated_at"}
	ErrNotFound  = errors.New("list not found")
	ErrDuplicate = errors.New("list already exists")
)

type database struct {
	db store.DBTX
}

func NewDatabase(db store.DBTX) database {
	return database{db: db}
}

func (d *database) get(ctx context.Context, id uuid.UUID) (List, error) {
	query, args, err := psql.
		Select(allCols...).
		From(tableName).
		Where(sq.Eq{"id": id}).
		ToSql()
	if err != nil {
		return List{}, err
	}

	rows, err := d.db.Query(ctx, query, args...)
	if err != nil {
		return List{}, err
	}
	return pgx.CollectOneRow(rows, pgx.RowToStructByName[List])
}

func (d *database) delete(ctx context.Context, id uuid.UUID) error {
	query, args, err := psql.
		Delete(tableName).
		Where(sq.Eq{"id": id}).
		ToSql()
	if err != nil {
		return err
	}

	_, err = d.db.Query(ctx, query, args...)
	if err != nil {
		return err
	}
	return nil
}

func (d *database) list(ctx context.Context, userID uuid.UUID) ([]List, error) {
	query, args, err := psql.
		Select(tableName).
		Where(sq.Eq{"user_id": userID}).
		ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := d.db.Query(ctx, query, args...)
	if err != nil {
		return []List{}, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByName[List])
}

func (d *database) create(ctx context.Context, l List) (List, error) {
	query, args, err := psql.Insert(tableName).
		Columns(allCols...).
		Values().
		Suffix("RETURNING " + strings.Join(allCols, ", ")).
		ToSql()
	if err != nil {
		return List{}, err
	}

	rows, err := d.db.Query(ctx, query, args)
	if err != nil {
		return List{}, err
	}
	list, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[List])
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation {
		return List{}, ErrDuplicate
	}
	return list, err
}
