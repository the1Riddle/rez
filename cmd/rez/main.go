package main

import (
	"fmt"
	"io"
	"os"

	"github.com/the1Riddle/rez/internal/repl"
	"github.com/the1Riddle/rez/internal/run"
)

func main() {
	exitCode := runMain(os.Args[1:], os.Stdout, os.Stderr)
	os.Exit(exitCode)
}

func runMain(args []string, out io.Writer, errOut io.Writer) int {
	if len(args) == 0 {
		repl.Start(os.Stdin, out, errOut)
		return 0
	}
	if len(args) > 1 {
		fmt.Fprintln(errOut, "usage: rez [file.rez]")
		return 2
	}
	b, err := os.ReadFile(args[0])
	if err != nil {
		fmt.Fprintf(errOut, "failed to read %s: %v\n", args[0], err)
		return 1
	}
	r := run.NewRunner(out)
	if err := r.Execute(string(b)); err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	return 0
}
