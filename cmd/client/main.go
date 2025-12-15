package main

import (
	"os"

	"github.com/master/pow/internal/bootstrap"
)

func main() {
	app := bootstrap.NewClientApplication()

	if err := app.Initialize(); err != nil {
		app.Logger.Fatal().Err(err).Msg("initialization failed")
	}

	if err := app.Run(); err != nil {
		app.Logger.Fatal().Err(err).Msg("client failed")
		os.Exit(1)
	}
}
