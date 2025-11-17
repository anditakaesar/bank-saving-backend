package params

import "github.com/shopspring/decimal"

type GetAccountsParam struct {
	CustomerID int64
	Page       int
	Size       int
}

type CreateAccountParam struct {
	CustomerID    int64
	DepositTypeID int64
	Name          string
	Balance       decimal.Decimal
}

type UpdateAccountParam struct {
	ID         int64
	CustomerID int64
	Name       string
}

type UpdateAccountBalance struct {
	ID         int64
	CustomerID int64
	Amount     decimal.Decimal
}
