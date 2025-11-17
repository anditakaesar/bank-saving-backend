package repository

import (
	"context"
	"fmt"

	"anditakaesar.com/bank-saving-system/internal/constants"
	"anditakaesar.com/bank-saving-system/internal/errs"
	"anditakaesar.com/bank-saving-system/internal/models"
	"anditakaesar.com/bank-saving-system/internal/params"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
)

type DepositTypeRepository interface {
	GetDepositTypes(ctx context.Context, page, size int) ([]models.DepositType, error)
	CreateDepositType(ctx context.Context, name string, interestRate decimal.Decimal) (*models.DepositType, error)
	UpdateDepositType(ctx context.Context, param params.UpdateDepositTypeParam) (*models.DepositType, error)
	DeleteDepositType(ctx context.Context, id int64) (*models.DepositType, error)
}

type depositTypeRepository struct {
	db *pgxpool.Pool
}

func NewDepositTypeRepository(db *pgxpool.Pool) DepositTypeRepository {
	return &depositTypeRepository{db: db}
}

func (r *depositTypeRepository) GetDepositTypes(ctx context.Context, page, size int) ([]models.DepositType, error) {
	if page < constants.DEFAULT_PAGE {
		page = constants.DEFAULT_PAGE
	}
	if size < 0 {
		size = constants.DEFAULT_PAGE_SIZE
	}

	offset := (page - 1) * size

	const query = `
        SELECT id, name, annual_interest_rate, created_at, updated_at, deleted_at
        FROM deposit_types
        WHERE deleted_at IS NULL
        ORDER BY id
        LIMIT $1 OFFSET $2
    `

	rows, err := r.db.Query(ctx, query, size, offset)
	if err != nil {
		return nil, fmt.Errorf("query deposit_types: %w", err)
	}
	defer rows.Close()

	depositTypes := []models.DepositType{}

	for rows.Next() {
		var c models.DepositType
		err := rows.Scan(
			&c.ID,
			&c.Name,
			&c.AnnualInterestRate,
			&c.CreatedAt,
			&c.UpdatedAt,
			&c.DeletedAt,
		)
		if err != nil {
			return nil, err
		}
		depositTypes = append(depositTypes, c)
	}

	return depositTypes, rows.Err()
}

func (r *depositTypeRepository) CreateDepositType(ctx context.Context, name string, interestRate decimal.Decimal) (*models.DepositType, error) {
	const query = `
        INSERT INTO deposit_types (name, annual_interest_rate)
        VALUES ($1, $2)
        RETURNING id, name, annual_interest_rate, created_at, updated_at, deleted_at;
    `

	var c models.DepositType

	err := r.db.QueryRow(ctx, query, name, interestRate).Scan(
		&c.ID,
		&c.Name,
		&c.AnnualInterestRate,
		&c.CreatedAt,
		&c.UpdatedAt,
		&c.DeletedAt,
	)
	if err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok {
			if pgErr.Code == constants.PGERR_DUPLICATE_CODE { // duplicate err
				return nil, errs.ErrDepositTypeNameExists
			}
		}
		return nil, err
	}

	return &c, nil
}

func (r *depositTypeRepository) UpdateDepositType(ctx context.Context, param params.UpdateDepositTypeParam) (*models.DepositType, error) {
	const query = `
		UPDATE deposit_types
		SET name = $1, annual_interest_rate = $2, updated_at = NOW()
		WHERE id = $3 AND deleted_at IS NULL
		RETURNING id, name, annual_interest_rate, created_at, updated_at, deleted_at
	`
	var c models.DepositType

	err := r.db.QueryRow(ctx, query, param.Name, param.AnnualInterestRate, param.ID).Scan(
		&c.ID,
		&c.Name,
		&c.AnnualInterestRate,
		&c.CreatedAt,
		&c.UpdatedAt,
		&c.DeletedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errs.ErrDepositTypeNotFoundOrDeleted
		}
		if pgErr, ok := err.(*pgconn.PgError); ok {
			if pgErr.Code == constants.PGERR_DUPLICATE_CODE { // duplicate err
				return nil, errs.ErrDepositTypeNameExists
			}
		}
		return nil, err
	}

	return &c, nil
}

func (r *depositTypeRepository) DeleteDepositType(ctx context.Context, id int64) (*models.DepositType, error) {
	const query = `
		UPDATE deposit_types
		SET updated_at = NOW(), deleted_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
		RETURNING id, name, annual_interest_rate, created_at, updated_at, deleted_at
	`
	var c models.DepositType

	err := r.db.QueryRow(ctx, query, id).Scan(
		&c.ID,
		&c.Name,
		&c.AnnualInterestRate,
		&c.CreatedAt,
		&c.UpdatedAt,
		&c.DeletedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errs.ErrDepositTypeNotFoundOrDeleted
		}
		return nil, err
	}

	return &c, nil
}
