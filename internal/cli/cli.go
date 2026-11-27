// Package cli wires the Markdown outline pipeline to the command line.
package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"runtime/debug"
	"strings"
	"unicode"

	"github.com/spf13/pflag"

	"github.com/liguyon/mdtoc/internal/outline"
	"github.com/liguyon/mdtoc/internal/parse"
	"github.com/liguyon/mdtoc/internal/render"
	"github.com/liguyon/mdtoc/internal/source"
)

const usage = `Usage: mdtoc [-L N] [--ascii] [FILE | -]

Read FILE, or read stdin with - or when FILE is omitted and stdin is piped.

  -L, --depth N  Show headings through level N
      --ascii    Use ASCII tree connectors
  -h, --help     Show this help
  -V, --version  Show the version
`

// version can be set with go build -ldflags "-X github.com/liguyon/mdtoc/internal/cli.version=VALUE".
var version string

// Run executes mdtoc using the supplied process arguments, streams, and environment.
func Run(
	args []string, stdin io.Reader, stdout, stderr io.Writer,
	getenv func(string) string, stdinIsTTY bool,
) int {
	flags := pflag.NewFlagSet("mdtoc", pflag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.Usage = func() { fmt.Fprint(flags.Output(), usage) }
	depth := flags.IntP("depth", "L", 0, "show headings through level N")
	ascii := flags.Bool("ascii", false, "use ASCII tree connectors")
	showVersion := flags.BoolP("version", "V", false, "show the version")

	if err := flags.Parse(args); errors.Is(err, pflag.ErrHelp) {
		return writeOutput(stdout, stderr, usage)
	} else if err != nil {
		return usageError(stderr, err.Error())
	}
	if flags.Changed("depth") && *depth < 1 {
		return usageError(stderr, "depth must be at least 1")
	}
	if *showVersion {
		return writeOutput(stdout, stderr, "mdtoc "+buildVersion()+"\n")
	}

	name := "<stdin>"
	input := stdin
	switch flags.NArg() {
	case 0:
		if stdinIsTTY {
			return usageError(stderr, "missing FILE")
		}
	case 1:
		if path := flags.Arg(0); path != "-" {
			name = path
			file, err := os.Open(path) // #nosec G304 - The positional argument is the requested input path.
			if err != nil {
				return reportFailure(stderr, err)
			}
			defer file.Close()
			input = file
		}
	default:
		return usageError(stderr, "expected at most one FILE")
	}

	options := render.Options{MaxLevel: *depth, ASCII: *ascii || !utf8Locale(getenv)}
	if err := runPipeline(name, input, stdout, options); err != nil {
		return reportFailure(stderr, err)
	}
	return 0
}

func runPipeline(name string, input io.Reader, stdout io.Writer, options render.Options) error {
	doc, err := source.Read(name, input)
	if err != nil {
		return err
	}
	body, frontmatterLines := parse.SplitFrontmatter(doc.Text)
	headings, err := parse.Headings(body, frontmatterLines)
	if err != nil {
		return err
	}
	options.Root = displayName(doc.Name)
	return render.Render(stdout, outline.Build(headings, doc.Lines), options)
}

func utf8Locale(getenv func(string) string) bool {
	for _, name := range [...]string{"LC_ALL", "LC_CTYPE", "LANG"} {
		if value := getenv(name); value != "" {
			locale := strings.ToLower(value)
			return strings.Contains(locale, "utf8") || strings.Contains(locale, "utf-8")
		}
	}
	return false
}

func displayName(path string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' {
			return ' '
		}
		return r
	}, strings.ToValidUTF8(path, "\uFFFD"))
}

func buildVersion() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}

func writeOutput(stdout, stderr io.Writer, output string) int {
	if _, err := io.WriteString(stdout, output); err != nil {
		return reportFailure(stderr, err)
	}
	return 0
}

func usageError(stderr io.Writer, message string) int {
	fmt.Fprintf(stderr, "mdtoc: %s\n", message)
	return 2
}

func reportFailure(stderr io.Writer, err error) int {
	fmt.Fprintf(stderr, "mdtoc: %v\n", err)
	return 1
}
