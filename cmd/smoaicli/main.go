// Package main is the entry point for smoaicli.
package main

import (
	"os"

	"github.com/smorand/smoaicli/internal/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		os.Exit(1)
	}
}
