package main

import (
	"context"
	"log"

	"anditakaesar.com/bank-saving-system/internal/config"
	"anditakaesar.com/bank-saving-system/internal/server"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
)

func main() {
	cfg := config.Load()

	pool, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Unable to connect database: %v", err)
	}

	e := echo.New()
	server.SetupRoutes(e, pool)

	e.Logger.Fatal(e.Start(":" + cfg.Port))
}
