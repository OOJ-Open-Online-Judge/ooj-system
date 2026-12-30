package main

import (
	"log/slog"
	"ooj-system/cmd"
	"ooj-system/internal/config"
	"os"

	"github.com/spf13/cobra"
)

func main() {

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("Failed to load config", "error", err.Error())
		os.Exit(1)
	}

	root := &cobra.Command{Use: "ooj"}
	root.AddCommand(
		newWebServerCommand(cfg, logger),
		newMigrateCommand(cfg, logger),
		&cobra.Command{
			Use:   "worker",
			Short: "Starts the worker",
			RunE:  cmd.Worker,
		},
	)

	if err := root.Execute(); err != nil {
		logger.Error("Failed while trying to run the cobra execute() function", "error", err)
		os.Exit(1)
	}

}

func newWebServerCommand(cfg *config.Root, logger *slog.Logger) *cobra.Command {
	return &cobra.Command{
		Use:   "webserver",
		Short: "Starts the webserver",
		RunE: func(_ *cobra.Command, _ []string) error {
			return cmd.WebServer(cfg, logger)
		},
	}
}

func newMigrateCommand(cfg *config.Root, logger *slog.Logger) *cobra.Command {
	c := &cobra.Command{Use: "migrate"}
	c.AddCommand(
		&cobra.Command{
			Use:   "up",
			Short: "Constructs the db schema",
			Long:  "Constructs the db schema by running the .sql files with suffix 'up' inside the migrations folder",
			RunE: func(_ *cobra.Command, _ []string) error {
				return cmd.RunMigrations(cfg, cmd.Up)
			},
		},
		&cobra.Command{
			Use:   "down",
			Short: "Destroys the db schema",
			Long:  "Destroys the db schema by running the .sql files with suffix 'down' inside the migrations folder",
			RunE: func(_ *cobra.Command, _ []string) error {
				return cmd.RunMigrations(cfg, cmd.Down)
			},
		},
	)
	return c
}
