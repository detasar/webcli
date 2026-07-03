package main

import (
	"os"

	"github.com/detasar/webcli/internal/cli"
)

func main() {
	os.Exit(cli.Execute(os.Args[1:], os.Stdout, os.Stderr))
}
