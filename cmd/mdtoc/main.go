// mdtoc entrypoint
package main

import (
	"os"

	"golang.org/x/term"

	"github.com/liguyon/mdtoc/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, os.Getenv,
		term.IsTerminal(int(os.Stdin.Fd()))))
}
