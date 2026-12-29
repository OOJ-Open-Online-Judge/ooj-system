package main

import (
	"fmt"
	"ooj-system/internal/config"
)

func main() {

	// load configs

	// create logger

	// root := &cobra.Command{Use: "ooj"}
	// root.AddCommand(
	// 	&cobra.Command{
	// 		Use:   "webserver",
	// 		Short: "Starts the webserver",
	// 		RunE:  cmd.WebServer,
	// 	},
	// 	&cobra.Command{
	// 		Use:   "migrate",
	// 		Short: "Updates the database tables with the files inside migrations dir",
	// 		RunE:  cmd.Migrate,
	// 	},
	// 	&cobra.Command{
	// 		Use:   "worker",
	// 		Short: "Starts the worker",
	// 		RunE:  cmd.Worker,
	// 	},
	// )

	// if err := root.Execute(); err != nil {
	// 	log.Fatal(err)
	// }

	cfg, _ := config.Load()
	fmt.Println(cfg)

}
