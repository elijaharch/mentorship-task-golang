package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/elijaharch/mentorship-task-golang/internal/feature/calculation/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type DBTX interface {
	Exec(ctx context.Context, query string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, query string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, query string, args ...any) pgx.Row
}

type CalculationRepository struct {
	db DBTX
}

func New(db DBTX) *CalculationRepository {
	return &CalculationRepository{db: db}
}

func (r *CalculationRepository) Create(ctx context.Context, calc domain.Calculation) (domain.Calculation, error) {
	const query = `
		INSERT INTO numbers (a, b, operation, result)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at`
	err := r.db.QueryRow(ctx,
		query,
		calc.A,
		calc.B,
		calc.Operation,
		calc.Result,
	).Scan(
		&calc.ID,
		&calc.CreatedAt,
	)
	if err != nil {
		return domain.Calculation{}, fmt.Errorf("create calculation: %w", err)
	}

	return calc, nil
}

func (r *CalculationRepository) Get(ctx context.Context, id int64) (domain.Calculation, error) {
	const query = `
		SELECT id, a, b, operation, result, created_at
		FROM numbers
		WHERE id = $1::bigint`

	var calc domain.Calculation
	err := r.db.QueryRow(ctx,
		query,
		id,
	).Scan(
		&calc.ID,
		&calc.A,
		&calc.B,
		&calc.Operation,
		&calc.Result,
		&calc.CreatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Calculation{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Calculation{}, fmt.Errorf("get calculation: %w", err)
	}

	return calc, nil
}

func (r *CalculationRepository) Update(ctx context.Context, id int64, calc domain.Calculation) (domain.Calculation, error) {
	const query = `
		UPDATE numbers
		SET a=$1, b=$2, operation=$3, result=$4
		WHERE id = $5::bigint
		RETURNING id, a, b, operation, result, created_at`

	err := r.db.QueryRow(ctx,
		query,
		calc.A,
		calc.B,
		calc.Operation,
		calc.Result,
		id,
	).Scan(
		&calc.ID,
		&calc.A,
		&calc.B,
		&calc.Operation,
		&calc.Result,
		&calc.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Calculation{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Calculation{}, fmt.Errorf("update calculation: %w", err)
	}

	return calc, nil
}

func (r *CalculationRepository) Delete(ctx context.Context, id int64) error {
	const query = `
		DELETE FROM numbers
		WHERE id = $1::bigint`

	commandTag, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete calculation: %w", err)
	}
	if commandTag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}

	return nil
}

func (r *CalculationRepository) List(ctx context.Context, opts domain.ListOptions) ([]domain.Calculation, error) {
	const query = `
		SELECT id, a, b, operation, result, created_at
		FROM numbers
		ORDER BY id DESC
		LIMIT $1 OFFSET $2`
	rows, err := r.db.Query(ctx, query, opts.Limit, opts.Offset)
	if err != nil {
		return nil, fmt.Errorf("list calculations: %w", err)
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[domain.Calculation])
}
