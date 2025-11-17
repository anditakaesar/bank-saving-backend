package repository

import (
	"context"
	"fmt"

	"anditakaesar.com/bank-saving-system/internal/constants"
	"anditakaesar.com/bank-saving-system/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CustomerRepository interface {
	GetCustomers(ctx context.Context, page, size int) ([]models.Customer, error)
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
	if size < constants.DEFAULT_PAGE {
		size = constants.DEFAULT_PAGE_SIZE
	}

	offset := (page - 1) * size

	query := `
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
