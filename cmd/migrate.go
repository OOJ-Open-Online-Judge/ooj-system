package cmd

import (
	"ooj-system/internal/config"

	migrate "github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func RunMigrations(cfg *config.Root, upDownFn func(*migrate.Migrate) error) error {
	cli, err := migrate.New("file://migrations", cfg.Postgres.Url)
	if err != nil {
		return err
	}
	defer cli.Close()
	return upDownFn(cli)
}

func Up(cli *migrate.Migrate) error {
	return cli.Up()
}

func Down(cli *migrate.Migrate) error {
	return cli.Down()
}
