package main

import (
	"context"
	"log"
	"ooj-system/internal/contestant"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {

	pool, err := pgxpool.New(context.Background(), "postgres://postgres:mysecretpassword@localhost:5432/postgres?sslmode=disable")
	if err != nil {
		log.Fatal("Error while creating connection pool")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	if err := pool.Ping(ctx); err != nil {
		log.Fatal("Unable to ping the database on start")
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

}
