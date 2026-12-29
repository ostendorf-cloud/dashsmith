// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"os"

	"github.com/ostendorf-cloud/dashsmith/internal/cli"
)

var version = "dev"

func main() {
	os.Exit(cli.Run(context.Background(), os.Args[1:], version, os.Stdout, os.Stderr))
}
