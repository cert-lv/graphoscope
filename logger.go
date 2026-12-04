package main

import (
	"os"
	"time"

	"github.com/rs/zerolog"
)

/*
 * Setup logger to the stdout
 */
func setupLogger() error {
	stdout := zerolog.ConsoleWriter{
		Out:        os.Stdout,
		TimeFormat: time.RFC3339,
	}

	if config.Environment == "prod" {
		stdout.NoColor = true
	}

	log = zerolog.New(stdout).With().Timestamp().Logger()
	zerolog.SetGlobalLevel(config.Log.Level)

	return nil
}
