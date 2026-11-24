package main

import (
	"context"
	"os"

	"github.com/soulcodex/valado/cmd/di"
)

func main() {
	os.Exit(di.Run(context.Background(), os.Args[1:], os.Stdout, os.Stderr))
}
