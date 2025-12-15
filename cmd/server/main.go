package main

import (
	"os"

	"github.com/master/pow/internal/bootstrap"
)

func main() {
	app := bootstrap.NewServerApplication()

	if err := app.Initialize(); err != nil {
		app.Logger.Fatal().Err(err).Msg("initialization failed")
	}

	if err := app.Start(); err != nil {
		os.Exit(1)
	}
}
