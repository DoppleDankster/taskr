package user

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
	tableName         = "users"
	pgUniqueViolation = "23505"
)

var (
	psql         = sq.StatementBuilder.PlaceholderFormat(sq.Dollar)
	allCols      = []string{"id", "username", "email", "created_at", "updated_at"}
	ErrNotFound  = errors.New("task not found")
	ErrDuplicate = errors.New("task already exists")
)

// database exposes methods against the database
type database struct {
	db store.DBTX
}

func NewDatabase(db store.DBTX) database {
	return database{db: db}
}

func (d *database) GetByID(ctx context.Context, id uuid.UUID) (User, error) {
	query, args, err := psql.
		Select(allCols...).
		From(tableName).
		Where(sq.Eq{"id": id}).
		ToSql()
	if err != nil {
		return User{}, err
	}

	rows, err := d.db.Query(ctx, query, args...)
	if err != nil {
		return User{}, err
	}
	return pgx.CollectOneRow(rows, pgx.RowToStructByName[User])
}

func (d *database) List(ctx context.Context) ([]User, error) {
	query, args, err := psql.
		Select(allCols...).
		From(tableName).
		ToSql()
	if err != nil {
		return []User{}, err
	}
	rows, err := d.db.Query(ctx, query, args...)
	if err != nil {
		return []User{}, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByName[User])
}

func (d *database) create(ctx context.Context, u User) (User, error) {
	query, args, err := psql.Insert(tableName).
		Columns(allCols...).
		Values(u.ID, u.Username, u.Email, u.CreatedAt, u.UpdatedAt).
		Suffix("RETURNING " + strings.Join(allCols, ", ")).
		ToSql()
	if err != nil {
		return User{}, err
	}
	rows, err := d.db.Query(ctx, query, args...)
	if err != nil {
		return User{}, err
	}
	task, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[User])
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation {
		return User{}, ErrDuplicate
	}
	return task, err
}

func (d *database) delete(ctx context.Context, userID uuid.UUID) error {
	query, args, err := psql.
		Delete(tableName).
		Where(sq.Eq{"id": userID}).
		ToSql()
	if err != nil {
		return err
	}
	tag, err := d.db.Exec(ctx, query, args...)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
