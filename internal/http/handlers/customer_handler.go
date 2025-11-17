package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"anditakaesar.com/bank-saving-system/internal/errs"
	"anditakaesar.com/bank-saving-system/internal/http/dto"
	"anditakaesar.com/bank-saving-system/internal/service"
	"github.com/labstack/echo/v4"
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
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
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
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if strings.TrimSpace(req.Name) == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "name is required")
	}

	customer, err := h.customerService.CreateCustomer(c.Request().Context(), req.Name)
	if err != nil {
		if errors.Is(err, errs.ErrCustomerNameExists) {
			return echo.NewHTTPError(http.StatusConflict, errs.ErrCustomerNameExists.Error())
		}

		return echo.NewHTTPError(http.StatusInternalServerError, "failed to create customer")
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
		return echo.NewHTTPError(http.StatusBadRequest, "invalid customer id")
	}

	var req dto.UpdateCustomerRequest

	err = c.Bind(&req)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if strings.TrimSpace(req.Name) == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "name is required")
	}

	customer, err := h.customerService.UpdateCustomer(ctx, id, req.Name)
	if err != nil {
		if errors.Is(err, errs.ErrCustomerNotFoundOrDeleted) {
			return echo.NewHTTPError(http.StatusNotFound, "customer not found")
		}

		if errors.Is(err, errs.ErrCustomerNameExists) {
			return echo.NewHTTPError(http.StatusConflict, errs.ErrCustomerNameExists.Error())
		}

		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update customer")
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
		return echo.NewHTTPError(http.StatusBadRequest, "invalid customer id")
	}

	customer, err := h.customerService.DeleteCustomer(ctx, id)
	if err != nil {
		if errors.Is(err, errs.ErrCustomerNotFoundOrDeleted) {
			return echo.NewHTTPError(http.StatusNotFound, "customer not found")
		}

		return echo.NewHTTPError(http.StatusInternalServerError, "failed to delete customer")
	}

	return c.JSON(http.StatusOK, dto.ApiResponse[dto.CustomerItem]{
		Message: "success",
		Body: dto.CustomerItem{
			ID:   customer.ID,
			Name: customer.Name,
		},
	})
}
