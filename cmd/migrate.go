package cmd

import (
	"log/slog"
	"ooj-system/internal/config"

	migrate "github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func RunMigrations(cfg *config.Root, logger *slog.Logger, upDownFn func(*migrate.Migrate) error) error {
	logger.Debug("RunMigrations fn starts")
	logger.Debug("Creating migrate cli", "url", cfg.Postgres.GetURL())
	cli, err := migrate.New("file://migrations", cfg.Postgres.GetURL())
	if err != nil {
		return err
	}
	defer cli.Close()
	logger.Debug("RunMigrations fn ends")
	return upDownFn(cli)
}

func Up(cli *migrate.Migrate) error {
	return cli.Up()
}

func Down(cli *migrate.Migrate) error {
	return cli.Down()
}
