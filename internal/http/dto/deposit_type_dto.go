package dto

import (
	"strconv"

	"anditakaesar.com/bank-saving-system/internal/constants"
	"anditakaesar.com/bank-saving-system/internal/errs"
	"github.com/shopspring/decimal"
)

type ListDepositTypesParam struct {
	Page int `query:"page"`
	Size int `query:"size"`
}

func (req *ListDepositTypesParam) Parse(pageStr, sizeStr string) error {
	page, err := strconv.Atoi(pageStr)
	if err != nil {
		return errs.ErrDepositTypeParam
	}

	if page < 1 {
		req.Page = constants.DEFAULT_PAGE
	} else {
		req.Page = page
	}

	size, err := strconv.Atoi(sizeStr)
	if err != nil {
		return errs.ErrDepositTypeParam
	}

	if size < 1 {
		req.Size = constants.DEFAULT_PAGE_SIZE
	} else {
		req.Size = size
	}

	return nil
}

type DepositTypeItem struct {
	ID                 int64           `json:"id"`
	Name               string          `json:"name"`
	AnnualInterestRate decimal.Decimal `json:"annualInterestRate"`
}

type ListDepositTypesResponse struct {
	List []DepositTypeItem `json:"list"`
}

type CreateDepositTypeRequest struct {
	Name               string          `json:"name"`
	AnnualInterestRate decimal.Decimal `json:"annualInterestRate"`
}

type UpdateDepositTypeRequest struct {
	Name               string          `json:"name"`
	AnnualInterestRate decimal.Decimal `json:"annualInterestRate"`
}
