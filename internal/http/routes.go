package http

import (
	"anditakaesar.com/bank-saving-system/internal/http/handlers"
	"anditakaesar.com/bank-saving-system/internal/service"
	"github.com/labstack/echo/v4"
)

type RouteDependency struct {
	CustomerService    service.CustomerService
	DepositTypeService service.DepositTypeService
	AccountService     service.AccountService
}

func RegisterRoutes(e *echo.Echo, dep RouteDependency) {
	api := e.Group("/api")
	api.Use(CORSMiddleware())
	api.Use(AuthMiddleware)

	registerCustomerRoutes(api, dep.CustomerService, dep.AccountService)
	registerDepositTypeRoutes(api, dep.DepositTypeService)
}

func registerCustomerRoutes(api *echo.Group, customerService service.CustomerService, accountService service.AccountService) {
	customerHandler := handlers.NewCustomerHandler(customerService, accountService)
	customerGroup := api.Group("/customers")

	customerGroup.GET("", customerHandler.ListCustomers)
	customerGroup.POST("", customerHandler.CreateCustomer)
	customerGroup.PATCH("/:id", customerHandler.UpdateCustomer)
	customerGroup.DELETE("/:id", customerHandler.DeleteCustomer)

	custAccountGroup := customerGroup.Group("/:customerID/accounts")
	custAccountGroup.GET("", customerHandler.ListAccountByCustomer)
	custAccountGroup.POST("", customerHandler.CreateAccount)
	custAccountGroup.PATCH("/:accountID", customerHandler.UpdateAccount)
	custAccountGroup.POST("/:accountID/deposit", customerHandler.DepositAccount)
	custAccountGroup.POST("/:accountID/withdraw", customerHandler.WithdrawAccount)
	custAccountGroup.DELETE("/:accountID", customerHandler.DeleteAccount)
}

func registerDepositTypeRoutes(api *echo.Group, depositTypeService service.DepositTypeService) {
	depositTypeHandler := handlers.NewDepositTypeHandler(depositTypeService)
	depositTypeGroup := api.Group("/deposit-types")

	depositTypeGroup.GET("", depositTypeHandler.ListDepositTypes)
	depositTypeGroup.POST("", depositTypeHandler.CreateDepositType)
	depositTypeGroup.PATCH("/:id", depositTypeHandler.UpdateDepositType)
	depositTypeGroup.DELETE("/:id", depositTypeHandler.DeleteDepositType)
}
