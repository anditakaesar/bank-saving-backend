package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"anditakaesar.com/bank-saving-system/internal/errs"
	"anditakaesar.com/bank-saving-system/internal/http/dto"
	"anditakaesar.com/bank-saving-system/internal/params"
	"anditakaesar.com/bank-saving-system/internal/service"
	"github.com/labstack/echo/v4"
	"github.com/shopspring/decimal"
)

type CustomerHandler struct {
	customerService service.CustomerService
	accountService  service.AccountService
}

func NewCustomerHandler(customerService service.CustomerService, accountService service.AccountService) *CustomerHandler {
	return &CustomerHandler{
		customerService: customerService,
		accountService:  accountService,
	}
}

func (h *CustomerHandler) ListCustomers(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	size, _ := strconv.Atoi(c.QueryParam("size"))

	req := dto.ListCustomersRequest{
		Page: page,
		Size: size,
	}

	customers, err := h.customerService.ListCustomers(c.Request().Context(), req.Page, req.Size)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ApiResponse[any]{
			Body:    nil,
			Message: err.Error(),
		})
	}

	items := make([]dto.CustomerItem, 0, len(customers))
	for _, cust := range customers {
		items = append(items, dto.CustomerItem{
			ID:   cust.ID,
			Name: cust.Name,
		})
	}

	return c.JSON(http.StatusOK, dto.ApiResponse[dto.ListCustomersResponse]{
		Body: dto.ListCustomersResponse{
			List: items,
		},
		Message: "success",
	})
}

func (h *CustomerHandler) CreateCustomer(c echo.Context) error {
	var req dto.CreateCustomerRequest

	err := c.Bind(&req)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ApiResponse[any]{
			Message: "invalid request body",
		})
	}

	if strings.TrimSpace(req.Name) == "" {
		return c.JSON(http.StatusBadRequest, dto.ApiResponse[any]{
			Message: "name is required",
		})
	}

	customer, err := h.customerService.CreateCustomer(c.Request().Context(), req.Name)
	if err != nil {
		if errors.Is(err, errs.ErrCustomerNameExists) {
			return c.JSON(http.StatusConflict, dto.ApiResponse[any]{
				Message: errs.ErrCustomerNameExists.Error(),
			})
		}

		return c.JSON(http.StatusInternalServerError, dto.ApiResponse[any]{
			Message: "failed to create customer",
		})
	}

	return c.JSON(http.StatusCreated, dto.ApiResponse[dto.CustomerItem]{
		Body: dto.CustomerItem{
			ID:   customer.ID,
			Name: customer.Name,
		},
		Message: "success",
	})
}

func (h *CustomerHandler) UpdateCustomer(c echo.Context) error {
	ctx := c.Request().Context()

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ApiResponse[any]{
			Message: "invalid customer id",
		})
	}

	var req dto.UpdateCustomerRequest

	err = c.Bind(&req)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ApiResponse[any]{
			Message: "invalid request body",
		})
	}

	if strings.TrimSpace(req.Name) == "" {
		return c.JSON(http.StatusBadRequest, dto.ApiResponse[any]{
			Message: "name is required",
		})
	}

	customer, err := h.customerService.UpdateCustomer(ctx, id, req.Name)
	if err != nil {
		if errors.Is(err, errs.ErrCustomerNotFoundOrDeleted) {
			return c.JSON(http.StatusNotFound, dto.ApiResponse[any]{
				Message: "customer not found",
			})
		}

		if errors.Is(err, errs.ErrCustomerNameExists) {
			return c.JSON(http.StatusConflict, dto.ApiResponse[any]{
				Message: errs.ErrCustomerNameExists.Error(),
			})
		}

		return c.JSON(http.StatusInternalServerError, dto.ApiResponse[any]{
			Message: "failed to update customer",
		})
	}

	return c.JSON(http.StatusOK, dto.ApiResponse[dto.CustomerItem]{
		Message: "success",
		Body: dto.CustomerItem{
			ID:   customer.ID,
			Name: customer.Name,
		},
	})
}

func (h *CustomerHandler) DeleteCustomer(c echo.Context) error {
	ctx := c.Request().Context()

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ApiResponse[any]{
			Message: "invalid customer id",
		})
	}

	customer, err := h.customerService.DeleteCustomer(ctx, id)
	if err != nil {
		if errors.Is(err, errs.ErrCustomerNotFoundOrDeleted) {
			return c.JSON(http.StatusNotFound, dto.ApiResponse[any]{
				Message: "customer not found",
			})
		}

		return c.JSON(http.StatusInternalServerError, dto.ApiResponse[any]{
			Message: "failed to delete customer",
		})
	}

	return c.JSON(http.StatusOK, dto.ApiResponse[dto.CustomerItem]{
		Message: "success",
		Body: dto.CustomerItem{
			ID:   customer.ID,
			Name: customer.Name,
		},
	})
}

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
		return c.JSON(http.StatusBadRequest, dto.ApiResponse[any]{
			Message: "invalid customer id",
		})
	}

	accounts, err := h.accountService.ListAccountsByCustomer(ctx, params.GetAccountsParam{
		CustomerID: customerID,
		Page:       req.Page,
		Size:       req.Size,
	})

	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ApiResponse[any]{
			Message: "failed to fetch accounts by customer id",
		})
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
		return c.JSON(http.StatusBadRequest, dto.ApiResponse[any]{
			Message: "invalid customer id",
		})
	}

	var req dto.CreateAccountByCustomer
	err = c.Bind(&req)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ApiResponse[any]{
			Message: "invalid request body",
		})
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
			return c.JSON(http.StatusNotFound, dto.ApiResponse[any]{
				Message: errs.ErrCustomerNotFoundOrDeleted.Error(),
			})

		case errors.Is(err, errs.ErrDepositTypeNotFoundOrDeleted):
			return c.JSON(http.StatusNotFound, dto.ApiResponse[any]{
				Message: errs.ErrDepositTypeNotFoundOrDeleted.Error(),
			})

		case errors.Is(err, errs.ErrAccountInvalidBalance):
			return c.JSON(http.StatusBadRequest, dto.ApiResponse[any]{
				Message: errs.ErrAccountInvalidBalance.Error(),
			})

		case errors.Is(err, errs.ErrAccountNameExists):
			return c.JSON(http.StatusConflict, dto.ApiResponse[any]{
				Message: errs.ErrAccountNameExists.Error(),
			})

		default:
			return c.JSON(http.StatusInternalServerError, dto.ApiResponse[any]{
				Message: "failed to create account",
			})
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
		return c.JSON(http.StatusBadRequest, dto.ApiResponse[any]{
			Message: "invalid customer id",
		})
	}

	accountID, err := strconv.ParseInt(c.Param("accountID"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ApiResponse[any]{
			Message: "invalid account id",
		})
	}

	var req dto.UpdateAccountRequest
	err = c.Bind(&req)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ApiResponse[any]{
			Message: "invalid request body",
		})
	}

	account, err := h.accountService.UpdateAccount(c.Request().Context(), params.UpdateAccountParam{
		ID:         accountID,
		CustomerID: customerID,
		Name:       req.Name,
	})
	if err != nil {
		switch {
		case errors.Is(err, errs.ErrAccountNotFoundOrDeleted):
			return c.JSON(http.StatusNotFound, dto.ApiResponse[any]{
				Message: errs.ErrAccountNotFoundOrDeleted.Error(),
			})
		case errors.Is(err, errs.ErrAccountNameExists):
			return c.JSON(http.StatusConflict, dto.ApiResponse[any]{
				Message: errs.ErrAccountNameExists.Error(),
			})

		default:
			return c.JSON(http.StatusInternalServerError, dto.ApiResponse[any]{
				Message: "failed to update account",
			})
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
		return c.JSON(http.StatusBadRequest, dto.ApiResponse[any]{
			Message: "invalid customer id",
		})
	}

	accountID, err := strconv.ParseInt(c.Param("accountID"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ApiResponse[any]{
			Message: "invalid account id",
		})
	}

	var req dto.UpdateAccountBalanceRequest
	err = c.Bind(&req)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ApiResponse[any]{
			Message: "invalid request body",
		})
	}

	if req.Amount.LessThanOrEqual(decimal.Zero) {
		return c.JSON(http.StatusBadRequest, dto.ApiResponse[any]{
			Message: "invalid request body",
		})
	}

	account, err := h.accountService.DepositAccount(c.Request().Context(), params.UpdateAccountBalance{
		ID:         accountID,
		CustomerID: customerID,
		Amount:     req.Amount,
	})
	if err != nil {
		switch {
		case errors.Is(err, errs.ErrAccountNotFoundOrDeleted):
			return c.JSON(http.StatusNotFound, dto.ApiResponse[any]{
				Message: errs.ErrAccountNotFoundOrDeleted.Error(),
			})

		default:
			return c.JSON(http.StatusInternalServerError, dto.ApiResponse[any]{
				Message: "failed to deposit account",
			})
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
		return c.JSON(http.StatusBadRequest, dto.ApiResponse[any]{
			Message: "invalid customer id",
		})
	}

	accountID, err := strconv.ParseInt(c.Param("accountID"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ApiResponse[any]{
			Message: "invalid account id",
		})
	}

	var req dto.UpdateAccountBalanceRequest
	err = c.Bind(&req)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ApiResponse[any]{
			Message: "invalid request body",
		})
	}

	account, err := h.accountService.WithdrawAccount(c.Request().Context(), params.UpdateAccountBalance{
		ID:         accountID,
		CustomerID: customerID,
		Amount:     req.Amount,
	})
	if err != nil {
		switch {
		case errors.Is(err, errs.ErrAccountNotFoundOrDeleted):
			return c.JSON(http.StatusNotFound, dto.ApiResponse[any]{
				Message: errs.ErrAccountNotFoundOrDeleted.Error(),
			})
		case errors.Is(err, errs.ErrAccountInsufficientBalance):
			return c.JSON(http.StatusBadRequest, dto.ApiResponse[any]{
				Message: errs.ErrAccountInsufficientBalance.Error(),
			})

		default:
			return c.JSON(http.StatusInternalServerError, dto.ApiResponse[any]{
				Message: "failed to withdraw account",
			})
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
		return c.JSON(http.StatusBadRequest, dto.ApiResponse[any]{
			Message: "invalid customer id",
		})
	}

	accountID, err := strconv.ParseInt(c.Param("accountID"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ApiResponse[any]{
			Message: "invalid account id",
		})
	}

	account, err := h.accountService.DeleteAccount(c.Request().Context(), customerID, accountID)
	if err != nil {
		switch {
		case errors.Is(err, errs.ErrAccountNotFoundOrDeleted):
			return c.JSON(http.StatusNotFound, dto.ApiResponse[any]{
				Message: errs.ErrAccountNotFoundOrDeleted.Error(),
			})

		case errors.Is(err, errs.ErrAccountBalanceNotZero):
			return c.JSON(http.StatusConflict, dto.ApiResponse[any]{
				Message: errs.ErrAccountBalanceNotZero.Error(),
			})

		default:
			return c.JSON(http.StatusInternalServerError, dto.ApiResponse[any]{
				Message: "failed to delete account",
			})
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
