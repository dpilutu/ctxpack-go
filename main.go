package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/dpilutu/ctxpack-go/internal/pack"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "ctxpack:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("ctxpack", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	budget := fs.Int("budget", 2048, "token budget for the packed context")
	jsonOut := fs.Bool("json", false, "emit packing metadata as JSON")
	separator := fs.String("separator", "---", "separator between snippets")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("usage: ctxpack SNIPPET_DIR --budget 2048")
	}
	if *budget < 0 {
		return fmt.Errorf("budget must be zero or greater")
	}
	snippets, err := pack.LoadDir(fs.Arg(0))
	if err != nil {
		return err
	}
	res, err := pack.Fit(snippets, *budget, *separator)
	if err != nil {
		return err
	}
	if *jsonOut {
		return json.NewEncoder(out).Encode(res)
	}
	_, err = fmt.Fprint(out, res.Text)
	if err == nil && res.Text != "" && !strings.HasSuffix(res.Text, "\n") {
		_, err = fmt.Fprintln(out)
	}
	return err
}
