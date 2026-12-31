package cmd

import (
	"context"
	"errors"
	"log/slog"
	"ooj-system/internal/config"
	"ooj-system/internal/contestant"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	glide "github.com/valkey-io/valkey-glide/go/v2"
	glideConfig "github.com/valkey-io/valkey-glide/go/v2/config"
)

func WebServer(cfg *config.Root, logger *slog.Logger) error {

	// postgres client
	pool, errPool := NewPostgresClient(&cfg.Postgres)
	if errPool != nil {
		return errPool
	}
	defer pool.Close()

	// valkey client
	valkey, errValkey := NewValkeyClient(&cfg.Valkey)
	if errValkey != nil {
		return errValkey
	}
	defer valkey.Close()

	// gin groups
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

	router.Run(":" + cfg.WebServer.Port)
	return nil

}

func NewPostgresClient(cfg *config.Postgres) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(context.Background(), cfg.GetURL())
	if err != nil {
		return nil, errors.New("Error while creating connection pool")
	}
	ctx, cancel := context.WithTimeout(context.Background(), cfg.Timeout)
	defer cancel()
	if err := pool.Ping(ctx); err != nil {
		return nil, errors.New("Unable to ping the database on start")
	}
	return pool, err
}

func NewValkeyClient(cfg *config.Valkey) (*glide.Client, error) {
	glideCfg := glideConfig.NewClientConfiguration().WithAddress(
		&glideConfig.NodeAddress{
			Host: cfg.Host,
			Port: int(cfg.Port),
		},
	)
	valkeyClient, err := glide.NewClient(glideCfg)
	if err != nil {
		return nil, errors.New("Failed to create the valkey client")
	}
	if _, err := valkeyClient.Ping(context.Background()); err != nil {
		return nil, errors.New("Error when trying to ping valkey")
	}
	return valkeyClient, nil
}
