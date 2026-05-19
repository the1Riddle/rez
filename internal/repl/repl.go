package repl

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"github.com/the1Riddle/rez/internal/run"
)

	const (
		promptMain = "rez> "
		promptCont = "... "
		scriptPreamble = "#!/usr/bin/env rez\n"
	)

func Start(in io.Reader, out io.Writer, errOut io.Writer) {
	scanner := bufio.NewScanner(in)
	runner := run.NewRunner(out)
	var buffer strings.Builder
	braceDepth := 0

	for {
		if braceDepth > 0 {
			fmt.Fprint(out, promptCont)
		} else {
			fmt.Fprint(out, promptMain)
		}
		if !scanner.Scan() {
			return
		}
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)
		if braceDepth == 0 && (trimmed == "exit" || trimmed == "quit") {
			return
		}
		buffer.WriteString(line)
		buffer.WriteByte('\n')
		braceDepth += strings.Count(line, "{")
		braceDepth -= strings.Count(line, "}")

		if braceDepth > 0 {
			continue
		}

		src := buffer.String()
		buffer.Reset()
		if strings.TrimSpace(src) == "" {
			continue
		}

		if err := runner.Execute(scriptPreamble + src); err != nil {
			fmt.Fprintln(errOut, err)
		}
	}
}
