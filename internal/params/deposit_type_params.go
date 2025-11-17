package params

import "github.com/shopspring/decimal"

type UpdateDepositTypeParam struct {
	ID                 int64
	Name               string
	AnnualInterestRate decimal.Decimal
}
