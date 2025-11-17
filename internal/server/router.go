package server

import (
	"anditakaesar.com/bank-saving-system/internal/http"
	"anditakaesar.com/bank-saving-system/internal/repository"
	"anditakaesar.com/bank-saving-system/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
)

func SetupRoutes(e *echo.Echo, pool *pgxpool.Pool) {
	customerRepo := repository.NewCustomerRepository(pool)
	customerService := service.NewCustomerService(customerRepo)

	depositTypeRepo := repository.NewDepositTypeRepository(pool)
	depositTypeService := service.NewDepositTypeService(depositTypeRepo)

	accountRepo := repository.NewAccountRepository(pool)
	accountService := service.NewAccountService(accountRepo)

	http.RegisterRoutes(e, http.RouteDependency{
		CustomerService:    customerService,
		DepositTypeService: depositTypeService,
		AccountService:     accountService,
	})
}
