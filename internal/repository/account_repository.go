package repository

import (
	"context"
	"errors"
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

type AccountRepository interface {
	GetAccounts(ctx context.Context, param params.GetAccountsParam) ([]models.Account, error)
	CreateAccount(ctx context.Context, param params.CreateAccountParam) (*models.Account, error)
	UpdateAccount(ctx context.Context, param params.UpdateAccountParam) (*models.Account, error)
	UpdateAccountBalance(ctx context.Context, param params.UpdateAccountBalance) (*models.Account, error)
	DeleteAccount(ctx context.Context, customerID int64, accountID int64) (*models.Account, error)
}

type accountRepository struct {
	db *pgxpool.Pool
}

func NewAccountRepository(db *pgxpool.Pool) AccountRepository {
	return &accountRepository{db: db}
}

func (r *accountRepository) GetAccounts(ctx context.Context, param params.GetAccountsParam) ([]models.Account, error) {
	if param.Page < constants.DEFAULT_PAGE {
		param.Page = constants.DEFAULT_PAGE
	}
	if param.Size <= 0 {
		param.Size = constants.DEFAULT_PAGE_SIZE
	}

	offset := (param.Page - 1) * param.Size

	const query = `
		SELECT id, customer_id, name, balance, deposit_type_id, deposit_type_name, annual_interest_rate, created_at, updated_at, deleted_at
		FROM accounts
		WHERE customer_id = $1 AND deleted_at is NULL
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.Query(ctx, query, param.CustomerID, param.Size, offset)
	if err != nil {
		return nil, fmt.Errorf("query accounts: %w", err)
	}
	defer rows.Close()

	accounts := []models.Account{}

	for rows.Next() {
		var c models.Account
		err := rows.Scan(
			&c.ID,
			&c.CustomerID,
			&c.Name,
			&c.Balance,
			&c.DepositTypeID,
			&c.DepositTypeName,
			&c.AnnualInterestRate,
			&c.CreatedAt,
			&c.UpdatedAt,
			&c.DeletedAt,
		)
		if err != nil {
			return nil, err
		}
		accounts = append(accounts, c)
	}

	return accounts, rows.Err()
}

func (r *accountRepository) CreateAccount(ctx context.Context, param params.CreateAccountParam) (*models.Account, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}

	defer tx.Rollback(ctx)

	var customerExists bool
	err = tx.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM customers WHERE id=$1 AND deleted_at IS NULL)`,
		param.CustomerID,
	).Scan(&customerExists)
	if err != nil {
		return nil, err
	}

	if !customerExists {
		return nil, errs.ErrCustomerNotFoundOrDeleted
	}

	var depositTypeName string
	var annualInterestRate decimal.Decimal
	err = tx.QueryRow(ctx,
		`SELECT name, annual_interest_rate 
		 FROM deposit_types 
		 WHERE id=$1 AND deleted_at IS NULL`,
		param.DepositTypeID,
	).Scan(&depositTypeName, &annualInterestRate)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.ErrDepositTypeNotFoundOrDeleted
		}
		return nil, err
	}

	var account models.Account
	account.Balance = param.Balance
	account.CustomerID = param.CustomerID
	account.Name = param.Name
	account.DepositTypeID = param.DepositTypeID
	account.DepositTypeName = depositTypeName
	account.AnnualInterestRate = annualInterestRate

	err = tx.QueryRow(ctx,
		`INSERT INTO accounts 
		(customer_id, name, balance, deposit_type_id, deposit_type_name, annual_interest_rate)
		VALUES ($1,$2,$3,$4,$5,$6)
		RETURNING id, created_at, updated_at, deleted_at`,
		account.CustomerID, account.Name, account.Balance,
		account.DepositTypeID, account.DepositTypeName, account.AnnualInterestRate,
	).Scan(&account.ID, &account.CreatedAt, &account.UpdatedAt, &account.DeletedAt)
	if err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok {
			if pgErr.Code == constants.PGERR_DUPLICATE_CODE {
				return nil, errs.ErrAccountNameExists
			}
		}
		return nil, err
	}

	if account.Balance.Cmp(decimal.Zero) > 0 {
		_, err = tx.Exec(ctx,
			`INSERT INTO account_transactions 
			(account_id, amount, type)
			VALUES ($1, $2, $3)`,
			account.ID, account.Balance, constants.TRX_TYPE_DEPOSIT,
		)
		if err != nil {
			return nil, err
		}
	}

	err = tx.Commit(ctx)
	if err != nil {
		return nil, err
	}

	return &account, nil
}

func (r *accountRepository) UpdateAccount(ctx context.Context, param params.UpdateAccountParam) (*models.Account, error) {
	const query = `
		UPDATE accounts
		SET name = $1, updated_at = NOW()
		WHERE id = $2 AND customer_id = $3 AND deleted_at IS NULL
		RETURNING id, name, customer_id, deposit_type_name, annual_interest_rate, deposit_type_id, balance, created_at, updated_at, deleted_at
	`
	var c models.Account

	err := r.db.QueryRow(ctx, query, param.Name, param.ID, param.CustomerID).Scan(
		&c.ID,
		&c.Name,
		&c.CustomerID,
		&c.DepositTypeName,
		&c.AnnualInterestRate,
		&c.DepositTypeID,
		&c.Balance,
		&c.CreatedAt,
		&c.UpdatedAt,
		&c.DeletedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errs.ErrAccountNotFoundOrDeleted
		}

		if pgErr, ok := err.(*pgconn.PgError); ok {
			if pgErr.Code == constants.PGERR_DUPLICATE_CODE {
				return nil, errs.ErrAccountNameExists
			}
		}

		return nil, err
	}

	return &c, nil
}

func (r *accountRepository) UpdateAccountBalance(ctx context.Context, param params.UpdateAccountBalance) (*models.Account, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}

	defer tx.Rollback(ctx)

	var balance decimal.Decimal
	err = tx.QueryRow(ctx, `
		SELECT balance
		FROM accounts
		WHERE id = $1 AND customer_id = $2 AND deleted_at IS NULL
	`, param.ID, param.CustomerID).Scan(&balance)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errs.ErrAccountNotFoundOrDeleted
		}
		return nil, err
	}

	// deposit case
	newBalance := decimal.Sum(balance, param.Amount)

	var c models.Account
	// withdraw case
	// if newBalance < 0
	if newBalance.LessThan(decimal.Zero) {
		return nil, errs.ErrAccountInsufficientBalance
	}
	// update the balance
	err = tx.QueryRow(ctx, `
		UPDATE accounts
		SET balance = $1, updated_at = NOW()
		WHERE id = $2 AND customer_id = $3 AND deleted_at IS NULL
		RETURNING id, name, customer_id, deposit_type_name, annual_interest_rate, deposit_type_id, balance, created_at, updated_at, deleted_at 
	`, newBalance, param.ID, param.CustomerID).Scan(
		&c.ID,
		&c.Name,
		&c.CustomerID,
		&c.DepositTypeName,
		&c.AnnualInterestRate,
		&c.DepositTypeID,
		&c.Balance,
		&c.CreatedAt,
		&c.UpdatedAt,
		&c.DeletedAt,
	)

	if err != nil {
		return nil, err
	}

	transactionType := constants.TRX_TYPE_DEPOSIT
	if newBalance.LessThanOrEqual(balance) {
		transactionType = constants.TRX_TYPE_WITHDRAWAL
	}
	_, err = tx.Exec(ctx,
		`INSERT INTO account_transactions 
			(account_id, amount, type)
			VALUES ($1, $2, $3)`,
		param.ID, param.Amount, transactionType,
	)
	if err != nil {
		return nil, err
	}
	err = tx.Commit(ctx)
	if err != nil {
		return nil, err
	}

	return &c, nil
}

func (r *accountRepository) DeleteAccount(ctx context.Context, customerID int64, accountID int64) (*models.Account, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}

	defer tx.Rollback(ctx)

	var balance decimal.Decimal
	err = tx.QueryRow(ctx, `
		SELECT balance
		FROM accounts
		WHERE id = $1 AND customer_id = $2 AND deleted_at IS NULL FOR UPDATE
	`, accountID, customerID).Scan(&balance)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errs.ErrAccountNotFoundOrDeleted
		}
		return nil, err
	}

	if !balance.Equal(decimal.Zero) {
		return nil, errs.ErrAccountBalanceNotZero
	}

	const query = `
		UPDATE accounts
		SET deleted_at = NOW(), updated_at = NOW()
		WHERE id = $1 AND customer_id = $2 AND deleted_at IS NULL
		RETURNING id, name, customer_id, deposit_type_name, annual_interest_rate, deposit_type_id, balance, created_at, updated_at, deleted_at
	`
	var c models.Account

	err = tx.QueryRow(ctx, query, accountID, customerID).Scan(
		&c.ID,
		&c.Name,
		&c.CustomerID,
		&c.DepositTypeName,
		&c.AnnualInterestRate,
		&c.DepositTypeID,
		&c.Balance,
		&c.CreatedAt,
		&c.UpdatedAt,
		&c.DeletedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errs.ErrAccountNotFoundOrDeleted
		}

		return nil, err
	}

	err = tx.Commit(ctx)
	if err != nil {
		return nil, err
	}

	return &c, nil
}
