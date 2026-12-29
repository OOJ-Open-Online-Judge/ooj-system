package cmd

import (
	"context"
	"errors"
	"ooj-system/internal/contestant"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/spf13/cobra"
)

func WebServer(cmd *cobra.Command, args []string) error {

	pool, err := pgxpool.New(context.Background(), "postgres://postgres:mysecretpassword@localhost:5432/postgres?sslmode=disable")
	if err != nil {
		return errors.New("Error while creating connection pool")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	if err := pool.Ping(ctx); err != nil {
		return errors.New("Unable to ping the database on start")
	}

	router := gin.Default()
	contestantGroup := router.Group("/contestant")

	// repositories
	contestantRepository := contestant.NewContestantRepository(pool)

	// services
	contestantService := contestant.NewContestantService(contestantRepository)

	// handlers
	contestantHandler := contestant.NewContestantHandler(contestantGroup, contestantService)

	// registering routes
	contestantHandler.RegisterRoutes()

	router.Run(":8080")
	return nil

}
