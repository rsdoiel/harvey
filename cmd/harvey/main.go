// harvey works with a small language model. See "harvey help".
package main

import (
	"context"
	"os"

	"github.com/rsdoiel/harvey"
)

func main() {
	os.Exit(harvey.Run(context.Background(), os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
