package cli

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"syscall"
)

type usageError string

func (err usageError) Error() string { return string(err) }

func reportFailure(stderr io.Writer, err error) int {
	if usage, ok := errors.AsType[usageError](err); ok {
		fmt.Fprintf(stderr, "mdtoc: %s\nTry 'mdtoc --help'.\n", usage)
		return 2
	}
	fmt.Fprintf(stderr, "mdtoc: %v\n", err)
	return 1
}

func namedError(name string, err error) error {
	if pathErr, ok := errors.AsType[*fs.PathError](err); ok {
		err = pathErr.Err
	}
	return fmt.Errorf("%s: %w", name, err)
}

func stdoutError(err error) error {
	if err == nil || errors.Is(err, syscall.EPIPE) {
		return nil
	}
	return namedError("<stdout>", err)
}
