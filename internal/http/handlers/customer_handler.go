package handlers

import (
	"net/http"
	"strconv"

	"anditakaesar.com/bank-saving-system/internal/http/dto"
	"anditakaesar.com/bank-saving-system/internal/service"
	"github.com/labstack/echo/v4"
)

type CustomerHandler struct {
	customerService service.CustomerService
}

func NewCustomerHandler(customerService service.CustomerService) *CustomerHandler {
	return &CustomerHandler{customerService: customerService}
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
		return c.JSON(http.StatusInternalServerError, dto.ApiResponse{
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

	return c.JSON(http.StatusOK, dto.ApiResponse{
		Body: dto.ListCustomersResponse{
			List: items,
		},
		Message: "success",
	})
}
