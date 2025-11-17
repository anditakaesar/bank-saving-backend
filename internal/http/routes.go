package http

import (
	"anditakaesar.com/bank-saving-system/internal/http/handlers"
	"anditakaesar.com/bank-saving-system/internal/service"
	"github.com/labstack/echo/v4"
)

func RegisterRoutes(e *echo.Echo, customerService service.CustomerService) {
	api := e.Group("/api")
	api.Use(CORSMiddleware())
	api.Use(AuthMiddleware)

	customerHandler := handlers.NewCustomerHandler(customerService)
	customerGroup := api.Group("/customers")

	customerGroup.GET("", customerHandler.ListCustomers)
	customerGroup.POST("", customerHandler.CreateCustomer)
	customerGroup.PATCH("/:id", customerHandler.UpdateCustomer)
	customerGroup.DELETE("/:id", customerHandler.DeleteCustomer)
}
