// mdtoc entrypoint
package main

import (
	"os"
	"os/signal"
	"syscall"

	"golang.org/x/term"

	"github.com/liguyon/mdtoc/internal/cli"
)

func main() {
	signal.Notify(make(chan os.Signal, 1), syscall.SIGPIPE)
	os.Exit(cli.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, os.Getenv,
		term.IsTerminal(int(os.Stdin.Fd()))))
}
