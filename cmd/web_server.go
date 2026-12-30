package cmd

import (
	"context"
	"errors"
	"log/slog"
	"ooj-system/internal/config"
	"ooj-system/internal/contestant"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func WebServer(cfg *config.Root, logger *slog.Logger) error {

	pool, err := pgxpool.New(context.Background(), cfg.Postgres.Url)
	if err != nil {
		return errors.New("Error while creating connection pool")
	}

	ctx, cancel := context.WithTimeout(context.Background(), cfg.Postgres.Timeout)
	defer cancel()

	if err := pool.Ping(ctx); err != nil {
		return errors.New("Unable to ping the database on start")
	}

	router := gin.Default()
	contestantGroup := router.Group("/contestant")

	// gateways
	contestantPostgresGateway := contestant.NewContestantPostgresGateway(pool)

	// services
	contestantService := contestant.NewContestantService(contestantPostgresGateway)

	// handlers
	contestantHandler := contestant.NewContestantHandler(contestantGroup, contestantService)

	// registering routes
	contestantHandler.RegisterRoutes()

	router.Run(":" + cfg.WebServer.Port)
	return nil

}
