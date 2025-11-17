package models

import (
	"time"

	"github.com/shopspring/decimal"
)

type Customer struct {
	ID        int64
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

type DepositType struct {
	ID                 int64
	Name               string
	AnnualInterestRate decimal.Decimal
	CreatedAt          time.Time
	UpdatedAt          time.Time
	DeletedAt          *time.Time
}

type Account struct {
	ID         int64
	CustomerID int64
	Name       string
	Balance    decimal.Decimal

	DepositTypeID      int64
	DepositTypeName    string
	AnnualInterestRate decimal.Decimal

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

type TransactionType string

const (
	TransactionDeposit    TransactionType = "deposit"
	TransactionWithdrawal TransactionType = "withdrawal"
	TransactionInterest   TransactionType = "interest"
)

type AccountTransaction struct {
	ID        int64
	AccountID int64
	Amount    decimal.Decimal
	Type      TransactionType
	CreatedAt time.Time
}
