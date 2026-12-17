package main

import (
	"os"

	"github.com/astrogewgaw/koshka/app"
)

func main() {
	if err := app.Whiskers(); err != nil {
		os.Exit(1)
	}
}
