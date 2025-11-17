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
