package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTempAlipp(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}
	return path
}

func TestRunHelpFlags(t *testing.T) {
	for _, flag := range []string{"-h", "--help", "help"} {
		var stdout, stderr bytes.Buffer
		code := run([]string{flag}, strings.NewReader(""), &stdout, &stderr)
		if code != 0 {
			t.Errorf("arg %q: expected exit code 0, got %d (stderr=%q)", flag, code, stderr.String())
		}
		if stderr.Len() != 0 {
			t.Errorf("arg %q: expected empty stderr, got %q", flag, stderr.String())
		}
		out := stdout.String()
		for _, want := range []string{"Колдонуу", "Usage", "compile", "run", "fmt", "ast", "version"} {
			if !strings.Contains(out, want) {
				t.Errorf("arg %q: expected help output to contain %q, got %q", flag, want, out)
			}
		}
	}
}

func TestRunFileDirectAndSubcommand(t *testing.T) {
	path := writeTempAlipp(t, "hello.alipp", "сакта аты = \"Дүйнө\";\nкөрсөтүү(\"Салам, \" + аты);\n")

	cases := []struct {
		name string
		args []string
	}{
		{name: "direct", args: []string{path}},
		{name: "run subcommand", args: []string{"run", path}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tc.args, strings.NewReader(""), &stdout, &stderr)
			if code != 0 {
				t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, stderr.String())
			}
			if stderr.Len() != 0 {
				t.Fatalf("expected empty stderr, got %q", stderr.String())
			}
			if stdout.String() != "Салам, Дүйнө\n" {
				t.Fatalf("unexpected stdout: got %q, want %q", stdout.String(), "Салам, Дүйнө\n")
			}
		})
	}
}

func TestCompileToStdout(t *testing.T) {
	path := writeTempAlipp(t, "prog.alipp", "сакта x = 42;\nкөрсөтүү(x);\n")

	var stdout, stderr bytes.Buffer
	code := run([]string{"compile", path}, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", stderr.String())
	}
	want := "let x = 42;\nconsole.log(x);\n"
	if stdout.String() != want {
		t.Fatalf("unexpected compiled JS:\ngot:  %q\nwant: %q", stdout.String(), want)
	}
}

func TestCompileWithOutputFileBothOrders(t *testing.T) {
	srcPath := writeTempAlipp(t, "prog.alipp", "көрсөтүү(\"Салам\");\n")

	cases := []struct {
		name    string
		outName string
		args    func(outPath string) []string
	}{
		{
			name:    "file before -o",
			outName: "out1.js",
			args:    func(outPath string) []string { return []string{"compile", srcPath, "-o", outPath} },
		},
		{
			name:    "-o before file",
			outName: "out2.js",
			args:    func(outPath string) []string { return []string{"compile", "-o", outPath, srcPath} },
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			outPath := filepath.Join(t.TempDir(), tc.outName)
			var stdout, stderr bytes.Buffer
			code := run(tc.args(outPath), strings.NewReader(""), &stdout, &stderr)
			if code != 0 {
				t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, stderr.String())
			}
			if stdout.Len() != 0 {
				t.Fatalf("expected empty stdout when -o is used, got %q", stdout.String())
			}
			if stderr.Len() != 0 {
				t.Fatalf("expected empty stderr, got %q", stderr.String())
			}
			data, err := os.ReadFile(outPath)
			if err != nil {
				t.Fatalf("failed to read compiled output file: %v", err)
			}
			want := "console.log(\"Салам\");\n"
			if string(data) != want {
				t.Fatalf("unexpected file content:\ngot:  %q\nwant: %q", string(data), want)
			}
		})
	}
}

func TestRunParseErrorExitCode1(t *testing.T) {
	path := writeTempAlipp(t, "bad_syntax.alipp", "сакта = ;\n")

	var stdout, stderr bytes.Buffer
	code := run([]string{path}, strings.NewReader(""), &stdout, &stderr)
	if code != 1 {
		t.Fatalf("expected exit code 1, got %d", code)
	}
	if !strings.Contains(stderr.String(), "Синтаксис каталары:\n") {
		t.Fatalf("expected Kyrgyz parse error header on stderr, got %q", stderr.String())
	}
}

func TestRunRuntimeErrorExitCode1(t *testing.T) {
	path := writeTempAlipp(t, "runtime_err.alipp", "белгисиз_ат + 1;\n")

	var stdout, stderr bytes.Buffer
	code := run([]string{"run", path}, strings.NewReader(""), &stdout, &stderr)
	if code != 1 {
		t.Fatalf("expected exit code 1, got %d", code)
	}
	if !strings.Contains(stderr.String(), "КАТАЛЫК:") {
		t.Fatalf("expected runtime error on stderr, got %q", stderr.String())
	}
}

func TestRunMissingFileExitCode1(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "does_not_exist.alipp")

	for _, args := range [][]string{
		{missing},
		{"run", missing},
		{"compile", missing},
	} {
		var stdout, stderr bytes.Buffer
		code := run(args, strings.NewReader(""), &stdout, &stderr)
		if code != 1 {
			t.Errorf("args %v: expected exit code 1, got %d", args, code)
		}
		if stderr.Len() == 0 {
			t.Errorf("args %v: expected error output on stderr", args)
		}
	}
}

func TestInvalidCompileFlagsAndArgsExitCode1(t *testing.T) {
	srcPath := writeTempAlipp(t, "ok.alipp", "сакта x = 1;\n")

	cases := [][]string{
		{"compile"},
		{"compile", srcPath, "-o"},
		{"compile", "-o"},
		{"compile", "-o", "out.js"},
		{"compile", srcPath, "--unknown"},
		{"compile", srcPath, "extra.alipp"},
		{"compile", "-o", "a.js", "-o", "b.js", srcPath},
		{"--unknown"},
		{"run"},
		{"run", srcPath, "extra.alipp"},
		{"unknown", "arg"},
	}

	for _, args := range cases {
		var stdout, stderr bytes.Buffer
		code := run(args, strings.NewReader(""), &stdout, &stderr)
		if code != 1 {
			t.Errorf("args %v: expected exit code 1, got %d", args, code)
		}
		if stderr.Len() == 0 {
			t.Errorf("args %v: expected error and usage on stderr", args)
		}
		if !strings.Contains(stderr.String(), "Usage:") {
			t.Errorf("args %v: expected usage text on stderr, got %q", args, stderr.String())
		}
	}
}

func TestREPLModeWithPipedExit(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run(nil, strings.NewReader("2 + 3;\nчыгуу\n"), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", stderr.String())
	}
	out := stdout.String()
	if !strings.Contains(out, "Бул alipp программалоо тили!") {
		t.Fatalf("expected Kyrgyz greeting in REPL output, got %q", out)
	}
	if !strings.Contains(out, "5\n") {
		t.Fatalf("expected REPL to evaluate 2 + 3 to 5, got %q", out)
	}
}

func TestVersionFlags(t *testing.T) {
	want := "alipp v" + version + "\n"
	for _, flag := range []string{"version", "-v", "--version"} {
		t.Run(flag, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run([]string{flag}, strings.NewReader(""), &stdout, &stderr)
			if code != 0 {
				t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, stderr.String())
			}
			if stderr.Len() != 0 {
				t.Fatalf("expected empty stderr, got %q", stderr.String())
			}
			if stdout.String() != want {
				t.Fatalf("unexpected stdout:\ngot:  %q\nwant: %q", stdout.String(), want)
			}
		})

		t.Run(flag+" with extra arg", func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run([]string{flag, "extra"}, strings.NewReader(""), &stdout, &stderr)
			if code != 1 {
				t.Fatalf("expected exit code 1, got %d", code)
			}
			if stdout.Len() != 0 {
				t.Fatalf("expected empty stdout, got %q", stdout.String())
			}
			if !strings.Contains(stderr.String(), "Usage:") {
				t.Fatalf("expected usage text on stderr, got %q", stderr.String())
			}
		})
	}
}

func TestFmtToStdout(t *testing.T) {
	raw := "сакта x=1+2;\nфунк кош(a,b){кайтар a+b;}\n"
	path := writeTempAlipp(t, "messy.alipp", raw)

	var stdout, stderr bytes.Buffer
	code := run([]string{"fmt", path}, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", stderr.String())
	}
	want := "сакта x = 1 + 2;\nфунк кош(a, b) {\n    кайтар a + b;\n}\n"
	if stdout.String() != want {
		t.Fatalf("unexpected formatted output:\ngot:  %q\nwant: %q", stdout.String(), want)
	}

	onDisk, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read original file: %v", err)
	}
	if string(onDisk) != raw {
		t.Fatalf("expected fmt without -w not to modify file on disk")
	}
}

func TestFmtWriteInPlaceBothOrders(t *testing.T) {
	raw := "сакта x=1+2;\nэгер(x>0){көрсөтүү(x);}\n"
	want := "сакта x = 1 + 2;\nэгер (x > 0) {\n    көрсөтүү(x);\n}\n"

	cases := []struct {
		name string
		args func(path string) []string
	}{
		{
			name: "-w before file",
			args: func(path string) []string { return []string{"fmt", "-w", path} },
		},
		{
			name: "file before -w",
			args: func(path string) []string { return []string{"fmt", path, "-w"} },
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := writeTempAlipp(t, "inplace.alipp", raw)
			if err := os.Chmod(path, 0o600); err != nil {
				t.Fatalf("failed to chmod temp file: %v", err)
			}

			var stdout, stderr bytes.Buffer
			code := run(tc.args(path), strings.NewReader(""), &stdout, &stderr)
			if code != 0 {
				t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, stderr.String())
			}
			if stdout.Len() != 0 {
				t.Fatalf("expected empty stdout with -w, got %q", stdout.String())
			}
			if stderr.Len() != 0 {
				t.Fatalf("expected empty stderr, got %q", stderr.String())
			}

			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("failed to read formatted file: %v", err)
			}
			if string(data) != want {
				t.Fatalf("unexpected formatted file:\ngot:  %q\nwant: %q", string(data), want)
			}

			info, err := os.Stat(path)
			if err != nil {
				t.Fatalf("failed to stat formatted file: %v", err)
			}
			if info.Mode().Perm() != 0o600 {
				t.Fatalf("expected file mode 0600 to be preserved, got %o", info.Mode().Perm())
			}
		})
	}
}

func TestFmtErrorsExitCode1(t *testing.T) {
	okPath := writeTempAlipp(t, "ok.alipp", "сакта x = 1;\n")
	badSrc := "сакта = ;\n"
	badPath := writeTempAlipp(t, "bad.alipp", badSrc)
	missingPath := filepath.Join(t.TempDir(), "missing.alipp")

	usageCases := [][]string{
		{"fmt"},
		{"fmt", "-w"},
		{"fmt", "--unknown", okPath},
		{"fmt", "-w", "-w", okPath},
		{"fmt", okPath, "extra.alipp"},
	}
	for _, args := range usageCases {
		var stdout, stderr bytes.Buffer
		code := run(args, strings.NewReader(""), &stdout, &stderr)
		if code != 1 {
			t.Errorf("args %v: expected exit code 1, got %d", args, code)
		}
		if !strings.Contains(stderr.String(), "Usage:") {
			t.Errorf("args %v: expected usage text on stderr, got %q", args, stderr.String())
		}
	}

	t.Run("missing file", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"fmt", missingPath}, strings.NewReader(""), &stdout, &stderr)
		if code != 1 {
			t.Fatalf("expected exit code 1, got %d", code)
		}
		if stderr.Len() == 0 {
			t.Fatalf("expected error on stderr")
		}
	})

	t.Run("parse error stdout mode", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"fmt", badPath}, strings.NewReader(""), &stdout, &stderr)
		if code != 1 {
			t.Fatalf("expected exit code 1, got %d", code)
		}
		if !strings.Contains(stderr.String(), "Синтаксис каталары:\n") {
			t.Fatalf("expected Kyrgyz parse error header on stderr, got %q", stderr.String())
		}
	})

	t.Run("parse error write mode leaves file intact", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"fmt", "-w", badPath}, strings.NewReader(""), &stdout, &stderr)
		if code != 1 {
			t.Fatalf("expected exit code 1, got %d", code)
		}
		if !strings.Contains(stderr.String(), "Синтаксис каталары:\n") {
			t.Fatalf("expected Kyrgyz parse error header on stderr, got %q", stderr.String())
		}
		data, err := os.ReadFile(badPath)
		if err != nil {
			t.Fatalf("failed to read file: %v", err)
		}
		if string(data) != badSrc {
			t.Fatalf("expected file to remain unchanged on parse error")
		}
	})
}

func TestASTCommand(t *testing.T) {
	okPath := writeTempAlipp(t, "ast_ok.alipp", "сакта x = 1 + 2;\n")
	emptyPath := writeTempAlipp(t, "ast_empty.alipp", "")
	badPath := writeTempAlipp(t, "ast_bad.alipp", "сакта = ;\n")
	missingPath := filepath.Join(t.TempDir(), "missing.alipp")

	t.Run("valid program", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"ast", okPath}, strings.NewReader(""), &stdout, &stderr)
		if code != 0 {
			t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, stderr.String())
		}
		if stderr.Len() != 0 {
			t.Fatalf("expected empty stderr, got %q", stderr.String())
		}
		want := "сакта x = (1 + 2);\n"
		if stdout.String() != want {
			t.Fatalf("unexpected AST output:\ngot:  %q\nwant: %q", stdout.String(), want)
		}
	})

	t.Run("empty program", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"ast", emptyPath}, strings.NewReader(""), &stdout, &stderr)
		if code != 0 {
			t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, stderr.String())
		}
		if stdout.Len() != 0 {
			t.Fatalf("expected empty stdout for empty program, got %q", stdout.String())
		}
		if stderr.Len() != 0 {
			t.Fatalf("expected empty stderr, got %q", stderr.String())
		}
	})

	t.Run("parse error", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"ast", badPath}, strings.NewReader(""), &stdout, &stderr)
		if code != 1 {
			t.Fatalf("expected exit code 1, got %d", code)
		}
		if !strings.Contains(stderr.String(), "Синтаксис каталары:\n") {
			t.Fatalf("expected Kyrgyz parse error header on stderr, got %q", stderr.String())
		}
	})

	t.Run("missing file", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"ast", missingPath}, strings.NewReader(""), &stdout, &stderr)
		if code != 1 {
			t.Fatalf("expected exit code 1, got %d", code)
		}
		if stderr.Len() == 0 {
			t.Fatalf("expected error on stderr")
		}
	})

	for _, args := range [][]string{
		{"ast"},
		{"ast", "-w"},
		{"ast", okPath, "extra.alipp"},
	} {
		var stdout, stderr bytes.Buffer
		code := run(args, strings.NewReader(""), &stdout, &stderr)
		if code != 1 {
			t.Errorf("args %v: expected exit code 1, got %d", args, code)
		}
		if !strings.Contains(stderr.String(), "Usage:") {
			t.Errorf("args %v: expected usage text on stderr, got %q", args, stderr.String())
		}
	}
}
