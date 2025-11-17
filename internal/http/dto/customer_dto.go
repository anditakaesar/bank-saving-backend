package dto

import "github.com/shopspring/decimal"

type ListCustomersRequest struct {
	Page int `query:"page"`
	Size int `query:"size"`
}

type CustomerItem struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type ListCustomersResponse struct {
	List []CustomerItem `json:"list"`
}

type CreateCustomerRequest struct {
	Name string `json:"name"`
}

type UpdateCustomerRequest struct {
	Name string `json:"name"`
}

type ListAccountByCustomerReq struct {
	Page int `query:"page"`
	Size int `query:"size"`
}

type AccountItem struct {
	ID                 int64           `json:"id"`
	Name               string          `json:"name"`
	DepositTypeName    string          `json:"depositTypeName"`
	AnnualInterestRate decimal.Decimal `json:"annualInterestRate"`
	Balance            decimal.Decimal `json:"balance"`
}

type ListAccountByCustomerResponse struct {
	List []AccountItem `json:"list"`
}

type CreateAccountByCustomer struct {
	Name          string          `json:"name"`
	DepositTypeID int64           `json:"depositTypeID"`
	Balance       decimal.Decimal `json:"balance"`
}
