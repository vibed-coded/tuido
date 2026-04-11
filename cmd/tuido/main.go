package main

import (
	"os"

	tuido "github.com/vibed-coded/tuido"
)

func main() {
	os.Exit(tuido.Run(os.Args[1:], os.Stdout, os.Stderr))
}
