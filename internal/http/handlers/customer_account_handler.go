package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"anditakaesar.com/bank-saving-system/internal/errs"
	"anditakaesar.com/bank-saving-system/internal/http/dto"
	"anditakaesar.com/bank-saving-system/internal/params"
	"github.com/labstack/echo/v4"
	"github.com/shopspring/decimal"
)

func (h *CustomerHandler) ListAccountByCustomer(c echo.Context) error {
	ctx := c.Request().Context()

	page, _ := strconv.Atoi(c.QueryParam("page"))
	size, _ := strconv.Atoi(c.QueryParam("size"))

	req := dto.ListAccountByCustomerReq{
		Page: page,
		Size: size,
	}

	customerID, err := strconv.ParseInt(c.Param("customerID"), 10, 64)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid customer id")
	}

	accounts, err := h.accountService.ListAccountsByCustomer(ctx, params.GetAccountsParam{
		CustomerID: customerID,
		Page:       req.Page,
		Size:       req.Size,
	})

	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to fetch accounts by customer id")
	}

	items := make([]dto.AccountItem, 0, len(accounts))
	for _, acc := range accounts {
		items = append(items, dto.AccountItem{
			ID:                 acc.ID,
			Name:               acc.Name,
			DepositTypeName:    acc.DepositTypeName,
			AnnualInterestRate: acc.AnnualInterestRate,
			Balance:            acc.Balance,
		})
	}

	return c.JSON(http.StatusOK, dto.ApiResponse[dto.ListAccountByCustomerResponse]{
		Body: dto.ListAccountByCustomerResponse{
			List: items,
		},
		Message: "success",
	})
}

func (h *CustomerHandler) CreateAccount(c echo.Context) error {
	customerID, err := strconv.ParseInt(c.Param("customerID"), 10, 64)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid customer id")
	}

	var req dto.CreateAccountByCustomer
	err = c.Bind(&req)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	account, err := h.accountService.CreateAccount(c.Request().Context(), params.CreateAccountParam{
		CustomerID:    customerID,
		DepositTypeID: req.DepositTypeID,
		Name:          req.Name,
		Balance:       req.Balance,
	})
	if err != nil {
		switch {
		case errors.Is(err, errs.ErrCustomerNotFoundOrDeleted):
			return echo.NewHTTPError(http.StatusNotFound, errs.ErrCustomerNotFoundOrDeleted.Error())

		case errors.Is(err, errs.ErrDepositTypeNotFoundOrDeleted):
			return echo.NewHTTPError(http.StatusNotFound, errs.ErrDepositTypeNotFoundOrDeleted.Error())

		case errors.Is(err, errs.ErrAccountInvalidBalance):
			return echo.NewHTTPError(http.StatusBadRequest, errs.ErrAccountInvalidBalance.Error())

		case errors.Is(err, errs.ErrAccountNameExists):
			return echo.NewHTTPError(http.StatusConflict, errs.ErrAccountNameExists.Error())

		default:
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to create account")
		}
	}

	return c.JSON(http.StatusCreated, dto.ApiResponse[dto.AccountItem]{
		Body: dto.AccountItem{
			ID:                 account.ID,
			Name:               account.Name,
			DepositTypeName:    account.DepositTypeName,
			AnnualInterestRate: account.AnnualInterestRate,
			Balance:            account.Balance,
		},
	})
}

func (h *CustomerHandler) UpdateAccount(c echo.Context) error {
	customerID, err := strconv.ParseInt(c.Param("customerID"), 10, 64)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid customer id")
	}

	accountID, err := strconv.ParseInt(c.Param("accountID"), 10, 64)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid account id")
	}

	var req dto.UpdateAccountRequest
	err = c.Bind(&req)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	account, err := h.accountService.UpdateAccount(c.Request().Context(), params.UpdateAccountParam{
		ID:         accountID,
		CustomerID: customerID,
		Name:       req.Name,
	})
	if err != nil {
		switch {
		case errors.Is(err, errs.ErrAccountNotFoundOrDeleted):
			return echo.NewHTTPError(http.StatusNotFound, errs.ErrAccountNotFoundOrDeleted.Error())
		case errors.Is(err, errs.ErrAccountNameExists):
			return echo.NewHTTPError(http.StatusConflict, errs.ErrAccountNameExists.Error())

		default:
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to update account")
		}
	}

	return c.JSON(http.StatusCreated, dto.ApiResponse[dto.AccountItem]{
		Body: dto.AccountItem{
			ID:                 account.ID,
			Name:               account.Name,
			DepositTypeName:    account.DepositTypeName,
			AnnualInterestRate: account.AnnualInterestRate,
			Balance:            account.Balance,
		},
		Message: "success",
	})
}

func (h *CustomerHandler) DepositAccount(c echo.Context) error {
	customerID, err := strconv.ParseInt(c.Param("customerID"), 10, 64)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid customer id")
	}

	accountID, err := strconv.ParseInt(c.Param("accountID"), 10, 64)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid account id")
	}

	var req dto.UpdateAccountBalanceRequest
	err = c.Bind(&req)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.Amount.LessThanOrEqual(decimal.Zero) {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	account, err := h.accountService.DepositAccount(c.Request().Context(), params.UpdateAccountBalance{
		ID:         accountID,
		CustomerID: customerID,
		Amount:     req.Amount,
	})
	if err != nil {
		switch {
		case errors.Is(err, errs.ErrAccountNotFoundOrDeleted):
			return echo.NewHTTPError(http.StatusNotFound, errs.ErrAccountNotFoundOrDeleted.Error())

		default:
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to deposit account")
		}
	}

	return c.JSON(http.StatusCreated, dto.ApiResponse[dto.AccountItem]{
		Body: dto.AccountItem{
			ID:                 account.ID,
			Name:               account.Name,
			DepositTypeName:    account.DepositTypeName,
			AnnualInterestRate: account.AnnualInterestRate,
			Balance:            account.Balance,
		},
		Message: "success",
	})
}

func (h *CustomerHandler) WithdrawAccount(c echo.Context) error {
	customerID, err := strconv.ParseInt(c.Param("customerID"), 10, 64)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid customer id")
	}

	accountID, err := strconv.ParseInt(c.Param("accountID"), 10, 64)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid account id")
	}

	var req dto.UpdateAccountBalanceRequest
	err = c.Bind(&req)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	account, err := h.accountService.WithdrawAccount(c.Request().Context(), params.UpdateAccountBalance{
		ID:         accountID,
		CustomerID: customerID,
		Amount:     req.Amount,
	})
	if err != nil {
		switch {
		case errors.Is(err, errs.ErrAccountNotFoundOrDeleted):
			return echo.NewHTTPError(http.StatusNotFound, errs.ErrAccountNotFoundOrDeleted.Error())
		case errors.Is(err, errs.ErrAccountInsufficientBalance):
			return echo.NewHTTPError(http.StatusBadRequest, errs.ErrAccountInsufficientBalance.Error())

		default:
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to withdraw account")
		}
	}

	return c.JSON(http.StatusCreated, dto.ApiResponse[dto.AccountItem]{
		Body: dto.AccountItem{
			ID:                 account.ID,
			Name:               account.Name,
			DepositTypeName:    account.DepositTypeName,
			AnnualInterestRate: account.AnnualInterestRate,
			Balance:            account.Balance,
		},
		Message: "success",
	})
}

func (h *CustomerHandler) DeleteAccount(c echo.Context) error {
	customerID, err := strconv.ParseInt(c.Param("customerID"), 10, 64)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid customer id")
	}

	accountID, err := strconv.ParseInt(c.Param("accountID"), 10, 64)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid account id")
	}

	account, err := h.accountService.DeleteAccount(c.Request().Context(), customerID, accountID)
	if err != nil {
		switch {
		case errors.Is(err, errs.ErrAccountNotFoundOrDeleted):
			return echo.NewHTTPError(http.StatusNotFound, errs.ErrAccountNotFoundOrDeleted.Error())

		case errors.Is(err, errs.ErrAccountBalanceNotZero):
			return echo.NewHTTPError(http.StatusConflict, errs.ErrAccountBalanceNotZero.Error())

		default:
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to delete account")
		}
	}

	return c.JSON(http.StatusCreated, dto.ApiResponse[dto.AccountItem]{
		Body: dto.AccountItem{
			ID:                 account.ID,
			Name:               account.Name,
			DepositTypeName:    account.DepositTypeName,
			AnnualInterestRate: account.AnnualInterestRate,
			Balance:            account.Balance,
		},
		Message: "success",
	})
}
