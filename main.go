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
		&cobra.Command{
			Use:   "webserver",
			Short: "Starts the webserver",
			RunE: func(_ *cobra.Command, _ []string) error {
				return cmd.WebServer(cfg, logger)
			},
		},
		&cobra.Command{
			Use:   "migrate",
			Short: "Updates the database tables with the files inside migrations dir",
			RunE:  cmd.Migrate,
		},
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
