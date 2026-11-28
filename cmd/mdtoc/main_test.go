//go:build linux

package main_test

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestClosedStdoutPipe(t *testing.T) {
	t.Parallel()

	binary := filepath.Join(t.TempDir(), "mdtoc")
	buildCtx, cancelBuild := context.WithTimeout(t.Context(), time.Minute)
	t.Cleanup(cancelBuild)
	build := exec.CommandContext(buildCtx, "go", "build", "-o", binary, ".") // #nosec G204 -- Output is a test-owned path.
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build mdtoc: %v\n%s", err, output)
	}

	t.Run("tree", func(t *testing.T) {
		t.Parallel()
		assertClosedStdout(t, binary, "-")
	})
	t.Run("json", func(t *testing.T) {
		t.Parallel()
		assertClosedStdout(t, binary, "--format=json", "-")
	})
}

func assertClosedStdout(t *testing.T, binary string, args ...string) {
	t.Helper()

	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	if err := reader.Close(); err != nil {
		t.Fatal(err)
	}

	runCtx, cancelRun := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancelRun()
	cmd := exec.CommandContext(runCtx, binary, args...) // #nosec G204 -- Executes the binary built by this test.
	var stderr bytes.Buffer
	cmd.Stdin = strings.NewReader("# Heading\n")
	cmd.Stdout = writer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil || stderr.Len() != 0 {
		t.Fatalf("mdtoc with closed stdout pipe returned %v and stderr %q, want exit 0 and empty stderr", err, stderr.String())
	}
}
