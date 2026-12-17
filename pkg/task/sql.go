package task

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
	tableName         = "task"
	pgUniqueViolation = "23505"
)

var (
	psql       = sq.StatementBuilder.PlaceholderFormat(sq.Dollar)
	allCols    = []string{"id", "list_id", "name", "details", "created_at", "updated_at", "is_starred", "due_date"}
	insertCols = []string{"id", "list_id", "name", "details", "due_date"}

	ErrNotFound  = errors.New("task not found")
	ErrDuplicate = errors.New("task already exists")
)

type database struct {
	db store.DBTX
}

func NewStore(db store.DBTX) database {
	return database{db: db}
}

func (d *database) GetByID(ctx context.Context, taskID uuid.UUID, listID uuid.UUID) (Task, error) {
	query, args, err := psql.
		Select("id", "list_id", "name", "details", "created_at", "updated_at").
		From(tableName).
		Where(sq.Eq{"id": taskID, "deleted_at": nil, "list_id": listID}).
		ToSql()
	if err != nil {
		return Task{}, err
	}

	rows, err := d.db.Query(ctx, query, args...)
	if err != nil {
		return Task{}, err
	}
	task, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[Task])
	if errors.Is(err, pgx.ErrNoRows) {
		return Task{}, err
	}
	return task, err
}

func (d *database) List(ctx context.Context, listID uuid.UUID) ([]Task, error) {
	query, args, err := psql.
		Select(allCols...).
		From(tableName).
		Where(sq.Eq{"deleted_at": nil, "list_id": listID}).
		ToSql()
	if err != nil {
		return []Task{}, err
	}
	rows, err := d.db.Query(ctx, query, args...)
	if err != nil {
		return []Task{}, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByName[Task])
}

func (d *database) Create(ctx context.Context, t Task) (Task, error) {
	query, args, err := psql.Insert(tableName).
		Columns(insertCols...).
		Values(uuid.New(), t.ListID, t.Name, t.Details, t.DueDate).
		Suffix("RETURNING " + strings.Join(allCols, ", ")).
		ToSql()
	if err != nil {
		return Task{}, err
	}
	rows, err := d.db.Query(ctx, query, args...)
	if err != nil {
		return Task{}, err
	}
	task, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[Task])
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation {
		return Task{}, ErrDuplicate
	}
	return task, err
}

func (d *database) Delete(ctx context.Context, listID uuid.UUID, taskID uuid.UUID) error {
	query, args, err := psql.
		Delete(tableName).
		Where(sq.Eq{"list_id": listID, "id": taskID}).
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
