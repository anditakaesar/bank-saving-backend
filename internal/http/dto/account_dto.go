package dto

import "github.com/shopspring/decimal"

type UpdateAccountRequest struct {
	Name string `json:"name"`
}

type UpdateAccountBalanceRequest struct {
	Amount decimal.Decimal `json:"amount"`
}
