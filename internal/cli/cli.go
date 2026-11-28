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

const usage = `Usage: mdtoc [-L N] [--ascii] [--dots] [--format=tree|json] [FILE | -]

Read FILE, or read stdin with - or when FILE is omitted and stdin is piped.

  -L, --depth N           Show headings through level N
      --ascii             Use ASCII tree connectors
      --dots              Use dot leaders before line ranges in tree output
      --format=tree|json  Select output format (default tree)
  -h, --help              Show this help
  -V, --version           Show the version
`

// version can be set with go build -ldflags "-X github.com/liguyon/mdtoc/internal/cli.version=VALUE".
var version string

// Run executes mdtoc using the supplied process arguments, streams, and environment.
func Run(
	args []string, stdin io.Reader, stdout, stderr io.Writer,
	getenv func(string) string, stdinIsTTY bool,
) int {
	if err := run(args, stdin, stdout, stderr, getenv, stdinIsTTY); err != nil {
		return reportFailure(stderr, err)
	}
	return 0
}

func run(
	args []string, stdin io.Reader, stdout, stderr io.Writer,
	getenv func(string) string, stdinIsTTY bool,
) error {
	flags := pflag.NewFlagSet("mdtoc", pflag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.Usage = func() { fmt.Fprint(flags.Output(), usage) }
	depth := flags.IntP("depth", "L", 0, "show headings through level N")
	ascii := flags.Bool("ascii", false, "use ASCII tree connectors")
	dots := flags.Bool("dots", false, "use dot leaders before line ranges in tree output")
	format := flags.String("format", "tree", "select output format (tree or json)")
	showVersion := flags.BoolP("version", "V", false, "show the version")

	if err := flags.Parse(args); errors.Is(err, pflag.ErrHelp) {
		return writeOutput(stdout, usage)
	} else if err != nil {
		return usageError(err.Error())
	}
	if err := validateOutputFlags(*depth, flags.Changed("depth"), *format); err != nil {
		return err
	}
	if *showVersion {
		return writeOutput(stdout, "mdtoc "+buildVersion()+"\n")
	}

	var filePath *string
	input := stdin
	switch flags.NArg() {
	case 0:
		if stdinIsTTY {
			return usageError("missing FILE")
		}
	case 1:
		if path := flags.Arg(0); path != "-" {
			file, err := os.Open(path) // #nosec G304 - The positional argument is the requested input path.
			if err != nil {
				return namedError(path, err)
			}
			defer file.Close()
			filePath = &path
			input = file
		}
	default:
		return usageError("expected at most one FILE")
	}

	options := render.Options{
		MaxLevel: *depth,
		ASCII:    *format == "tree" && (*ascii || !utf8Locale(getenv)),
		Dots:     *dots,
	}
	return runPipeline(filePath, input, stdout, stderr, *format, options)
}

func validateOutputFlags(depth int, depthSet bool, format string) error {
	if depthSet && depth < 1 {
		return usageError("depth must be at least 1")
	}
	if format != "tree" && format != "json" {
		return usageError(fmt.Sprintf("invalid --format value %q (expected tree or json)", format))
	}
	return nil
}

func runPipeline(
	filePath *string, input io.Reader, stdout, stderr io.Writer, format string, options render.Options,
) error {
	name := "<stdin>"
	if filePath != nil {
		name = *filePath
	}
	doc, err := source.Read(name, input)
	if err != nil {
		return namedError(name, err)
	}
	warningCodes := make([]string, 0, len(doc.Warnings))
	for _, warning := range doc.Warnings {
		fmt.Fprintf(stderr, "mdtoc: %s: warning: %s\n", doc.Name, warning.Message)
		warningCodes = append(warningCodes, warning.Code)
	}
	body, frontmatterLines := parse.SplitFrontmatter(doc.Text)
	headings, err := parse.Headings(body, frontmatterLines)
	if err != nil {
		return fmt.Errorf("%s: internal error: %w", doc.Name, err)
	}
	tree := outline.Build(headings, doc.Lines)
	if format == "json" {
		return stdoutError(render.JSON(stdout, tree, render.JSONOptions{
			FilePath: filePath, LineCount: doc.Lines, FrontMatterLines: frontmatterLines,
			MaxLevel: options.MaxLevel, WarningCodes: warningCodes,
		}))
	}
	options.Root = displayName(doc.Name)
	return stdoutError(render.Render(stdout, tree, options))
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

func writeOutput(stdout io.Writer, output string) error {
	_, err := io.WriteString(stdout, output)
	return stdoutError(err)
}
