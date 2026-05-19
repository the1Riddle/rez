package repl

import (
	"bytes"
	"strings"
	"testing"
)

func TestStartExecutesTopLevelStatements(t *testing.T) {
	in := strings.NewReader("print(1);\nquit\n")
	var out bytes.Buffer
	var errOut bytes.Buffer

	Start(in, &out, &errOut)

	if errOut.Len() != 0 {
		t.Fatalf("unexpected stderr: %q", errOut.String())
	}
	if !strings.Contains(out.String(), "1\n") {
		t.Fatalf("expected printed output in %q", out.String())
	}
}
