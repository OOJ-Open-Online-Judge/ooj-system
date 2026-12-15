package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"ooj-system/gateways/pg"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

func main() {

	pgClient, err := pgx.Connect(context.Background(), "postgres://postgres:mysecretpassword@localhost:5432/postgres?sslmode=disable")
	if err != nil {
		fmt.Println(err)
	}

	contestantPgGateway := pg.NewContestantPgGateway(pgClient)

	r := gin.Default()

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	if err := r.Run(); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}
