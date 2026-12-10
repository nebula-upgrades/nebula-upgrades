package main

import (
	"os"

	"nbl/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:]))
}
