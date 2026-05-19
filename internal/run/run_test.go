package run

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIntegrationPrograms(t *testing.T) {
	tests := []struct {
		file   string
		want   string
		isErr  bool
		errHas string
	}{
		{"hello.rez", "hello rez", false, ""},
		{"loop.rez", "10", false, ""},
		{"func.rez", "21", false, ""},
		{"type_error.rez", "", true, "type errors"},
	}

	for _, tc := range tests {
		t.Run(tc.file, func(t *testing.T) {
			path := filepath.Clean(filepath.Join("..", "..", "testdata", tc.file))
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read %s: %v", path, err)
			}
			var out bytes.Buffer
			r := NewRunner(&out)
			err = r.Execute(string(src))
			if tc.isErr {
				if err == nil {
					t.Fatalf("expected error")
				}
				if !strings.Contains(err.Error(), tc.errHas) {
					t.Fatalf("error %q does not contain %q", err.Error(), tc.errHas)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			got := strings.TrimSpace(out.String())
			if got != tc.want {
				t.Fatalf("wrong output got=%q want=%q", got, tc.want)
			}
		})
	}
}

func TestEntrypointMode(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   string
		isErr  bool
		errHas string
	}{
		{
			name:   "main_without_explicit_return_type",
			source: `func main() { print("ok"); }`,
			want:   "ok",
		},
		{
			name:   "main_with_void_return_type",
			source: `func main() void { print("ok"); }`,
			want:   "ok",
		},
		{
			name:   "missing_main",
			source: `func helper() void {}`,
			isErr:  true,
			errHas: "missing entrypoint",
		},
		{
			name:   "invalid_main_signature",
			source: `func main(x int) void {}`,
			isErr:  true,
			errHas: "invalid main signature",
		},
		{
			name:   "top_level_statement_not_allowed",
			source: `func main() void {} print("x");`,
			isErr:  true,
			errHas: "only contain function declarations",
		},
		{
			name:   "shebang_runs_as_script",
			source: "#!/usr/bin/env rez\nprint(\"script\");",
			want:   "script",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			r := NewRunner(&out)
			err := r.Execute(tc.source)
			if tc.isErr {
				if err == nil {
					t.Fatalf("expected error")
				}
				if !strings.Contains(err.Error(), tc.errHas) {
					t.Fatalf("error %q does not contain %q", err.Error(), tc.errHas)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			got := strings.TrimSpace(out.String())
			if got != tc.want {
				t.Fatalf("wrong output got=%q want=%q", got, tc.want)
			}
		})
	}
}
