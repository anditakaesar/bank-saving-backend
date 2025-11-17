package repository

import (
	"context"
	"fmt"

	"anditakaesar.com/bank-saving-system/internal/constants"
	"anditakaesar.com/bank-saving-system/internal/errs"
	"anditakaesar.com/bank-saving-system/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CustomerRepository interface {
	GetCustomers(ctx context.Context, page, size int) ([]models.Customer, error)
	CreateCustomer(ctx context.Context, name string) (*models.Customer, error)
	UpdateCustomer(ctx context.Context, id int64, name string) (*models.Customer, error)
	DeleteCustomer(ctx context.Context, id int64) (*models.Customer, error)
}

type customerRepository struct {
	db *pgxpool.Pool
}

func NewCustomerRepository(db *pgxpool.Pool) CustomerRepository {
	return &customerRepository{db: db}
}

func (r *customerRepository) GetCustomers(ctx context.Context, page, size int) ([]models.Customer, error) {
	if page < constants.DEFAULT_PAGE {
		page = constants.DEFAULT_PAGE
	}
	if size < 0 {
		size = constants.DEFAULT_PAGE_SIZE
	}

	offset := (page - 1) * size

	const query = `
        SELECT id, name, created_at, updated_at, deleted_at
        FROM customers
        WHERE deleted_at IS NULL
        ORDER BY id
        LIMIT $1 OFFSET $2
    `

	rows, err := r.db.Query(ctx, query, size, offset)
	if err != nil {
		return nil, fmt.Errorf("query customers: %w", err)
	}
	defer rows.Close()

	customers := []models.Customer{}

	for rows.Next() {
		var c models.Customer
		err := rows.Scan(
			&c.ID,
			&c.Name,
			&c.CreatedAt,
			&c.UpdatedAt,
			&c.DeletedAt,
		)
		if err != nil {
			return nil, err
		}
		customers = append(customers, c)
	}

	return customers, rows.Err()
}

func (r *customerRepository) CreateCustomer(ctx context.Context, name string) (*models.Customer, error) {
	const query = `
        INSERT INTO customers (name)
        VALUES ($1)
        RETURNING id, name, created_at, updated_at, deleted_at;
    `

	var c models.Customer

	err := r.db.QueryRow(ctx, query, name).Scan(
		&c.ID,
		&c.Name,
		&c.CreatedAt,
		&c.UpdatedAt,
		&c.DeletedAt,
	)
	if err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok {
			if pgErr.Code == constants.PGERR_DUPLICATE_CODE { // duplicate err
				return nil, errs.ErrCustomerNameExists
			}
		}
		return nil, err
	}

	return &c, nil
}

func (r *customerRepository) UpdateCustomer(ctx context.Context, id int64, name string) (*models.Customer, error) {
	const query = `
		UPDATE customers
		SET name = $1, updated_at = NOW()
		WHERE id = $2 AND deleted_at IS NULL
		RETURNING id, name, created_at, updated_at, deleted_at
	`
	var c models.Customer

	err := r.db.QueryRow(ctx, query, name, id).Scan(
		&c.ID,
		&c.Name,
		&c.CreatedAt,
		&c.UpdatedAt,
		&c.DeletedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errs.ErrCustomerNotFoundOrDeleted
		}

		if pgErr, ok := err.(*pgconn.PgError); ok {
			if pgErr.Code == constants.PGERR_DUPLICATE_CODE { // duplicate err
				return nil, errs.ErrCustomerNameExists
			}
		}

		return nil, err
	}

	return &c, nil
}

func (r *customerRepository) DeleteCustomer(ctx context.Context, id int64) (*models.Customer, error) {
	const query = `
		UPDATE customers
		SET deleted_at = NOW(), updated_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
		RETURNING id, name, created_at, updated_at, deleted_at
	`
	var c models.Customer

	err := r.db.QueryRow(ctx, query, id).Scan(
		&c.ID,
		&c.Name,
		&c.CreatedAt,
		&c.UpdatedAt,
		&c.DeletedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errs.ErrCustomerNotFoundOrDeleted
		}

		return nil, err
	}

	return &c, nil
}
