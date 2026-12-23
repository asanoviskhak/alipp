package main

import (
	"fmt"
	"io"
	"os"
	"os/user"
	"strings"

	"github.com/asanoviskhak/alipp/src/ast"
	"github.com/asanoviskhak/alipp/src/evaluator"
	"github.com/asanoviskhak/alipp/src/formatter"
	"github.com/asanoviskhak/alipp/src/lexer"
	"github.com/asanoviskhak/alipp/src/object"
	"github.com/asanoviskhak/alipp/src/parser"
	"github.com/asanoviskhak/alipp/src/repl"
	"github.com/asanoviskhak/alipp/src/transpiler"
)

var version = "0.2.0"

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		return runREPL(stdin, stdout)
	}

	switch args[0] {
	case "-h", "--help", "help":
		if len(args) > 1 {
			return usageError(stderr, "Ката: ашыкча аргументтер: %s\n\n", strings.Join(args[1:], " "))
		}
		printUsage(stdout)
		return 0

	case "-v", "--version", "version":
		return runVersion(args[1:], stdout, stderr)

	case "run":
		if len(args) != 2 || strings.HasPrefix(args[1], "-") {
			return usageError(stderr, "Ката: 'run' командасына бир файл жолу талап кылынат.\n")
		}
		return runFile(args[1], stdout, stderr)

	case "compile":
		return runCompile(args[1:], stdout, stderr)

	case "fmt":
		return runFmt(args[1:], stdout, stderr)

	case "ast":
		return runAST(args[1:], stdout, stderr)
	}

	if len(args) == 1 && !strings.HasPrefix(args[0], "-") {
		return runFile(args[0], stdout, stderr)
	}

	return usageError(stderr, "Ката: белгисиз команда же туура эмес аргументтер: %s\n\n", strings.Join(args, " "))
}

func runREPL(stdin io.Reader, stdout io.Writer) int {
	if u, err := user.Current(); err == nil && u != nil && u.Username != "" {
		fmt.Fprintf(stdout, "Салам %s! Бул alipp программалоо тили!\n", u.Username)
	} else {
		fmt.Fprint(stdout, "Салам! Бул alipp программалоо тили!\n")
	}
	fmt.Fprint(stdout, "Өзүңүз каалагандай тилди изилдеп көрүңүз\n\n")
	fmt.Fprint(stdout, "Бул жерден чыгуу үчүн 'чыгуу' деп терип 'Enter' басыңыз же 'Ctrl+C' баскычтарын басыңыз\n")
	fmt.Fprint(stdout, "Командалардын тизмесин көрүү үчүн ':жардам' териңиз\n\n")
	repl.Start(stdin, stdout)
	return 0
}

func runVersion(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 {
		return usageError(stderr, "Ката: ашыкча аргументтер: %s\n\n", strings.Join(args, " "))
	}
	fmt.Fprintf(stdout, "alipp v%s\n", version)
	return 0
}

func parseFile(path string, stderr io.Writer) (*ast.Program, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(stderr, "Файлды окуу катасы (%s): %s\n", path, err)
		return nil, false
	}

	l := lexer.New(string(data))
	p := parser.NewParser(l)
	program := p.ParseProgram()
	if len(p.Errors()) > 0 {
		repl.PrintParserErrors(stderr, p.Errors())
		return nil, false
	}
	return program, true
}

func runFile(path string, stdout, stderr io.Writer) int {
	program, ok := parseFile(path, stderr)
	if !ok {
		return 1
	}

	env := object.NewEnvironment()
	env.SetOutput(stdout)
	evaluated := evaluator.Eval(program, env)
	if evaluated != nil && evaluated.Type() == object.ERROR_OBJ {
		fmt.Fprintln(stderr, evaluated.Inspect())
		return 1
	}
	return 0
}

func runCompile(args []string, stdout, stderr io.Writer) int {
	var inputPath string
	var outPath string
	hasOutFlag := false

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-o" || strings.HasPrefix(arg, "-o="):
			if hasOutFlag {
				return usageError(stderr, "Ката: '-o' желеги бир нече жолу берилди.\n")
			}
			var val string
			if arg == "-o" {
				if i+1 >= len(args) || args[i+1] == "" || strings.HasPrefix(args[i+1], "-") {
					return usageError(stderr, "Ката: '-o' желеги үчүн чыгуу файлынын жолу берилген жок.\n")
				}
				val = args[i+1]
				i++
			} else {
				val = strings.TrimPrefix(arg, "-o=")
				if val == "" {
					return usageError(stderr, "Ката: '-o' желеги үчүн чыгуу файлынын жолу берилген жок.\n")
				}
			}
			hasOutFlag = true
			outPath = val
		case strings.HasPrefix(arg, "-"):
			return usageError(stderr, "Ката: белгисиз желек: %s\n\n", arg)
		default:
			if inputPath != "" {
				return usageError(stderr, "Ката: ашыкча аргумент: %s\n\n", arg)
			}
			inputPath = arg
		}
	}

	if inputPath == "" {
		return usageError(stderr, "Ката: компиляция үчүн .alipp файлы көрсөтүлгөн жок.\n")
	}

	program, ok := parseFile(inputPath, stderr)
	if !ok {
		return 1
	}

	js, err := transpiler.Transpile(program)
	if err != nil {
		fmt.Fprintf(stderr, "Компиляция катасы: %s\n", err)
		return 1
	}

	if outPath == "" {
		return writeStdout(stdout, stderr, js)
	}

	if err := os.WriteFile(outPath, []byte(js), 0o644); err != nil {
		fmt.Fprintf(stderr, "Файлды жазуу катасы (%s): %s\n", outPath, err)
		return 1
	}
	return 0
}

func runFmt(args []string, stdout, stderr io.Writer) int {
	var inputPath string
	writeInPlace := false

	for _, arg := range args {
		switch {
		case arg == "-w":
			if writeInPlace {
				return usageError(stderr, "Ката: '-w' желеги бир нече жолу берилди.\n")
			}
			writeInPlace = true
		case strings.HasPrefix(arg, "-"):
			return usageError(stderr, "Ката: белгисиз желек: %s\n\n", arg)
		default:
			if inputPath != "" {
				return usageError(stderr, "Ката: ашыкча аргумент: %s\n\n", arg)
			}
			inputPath = arg
		}
	}

	if inputPath == "" {
		return usageError(stderr, "Ката: форматтоо үчүн .alipp файлы көрсөтүлгөн жок.\n")
	}

	program, ok := parseFile(inputPath, stderr)
	if !ok {
		return 1
	}

	formatted := formatter.FormatProgram(program)

	if !writeInPlace {
		return writeStdout(stdout, stderr, formatted)
	}

	mode := os.FileMode(0o644)
	if info, err := os.Stat(inputPath); err == nil {
		mode = info.Mode().Perm()
	}
	if err := os.WriteFile(inputPath, []byte(formatted), mode); err != nil {
		fmt.Fprintf(stderr, "Файлды жазуу катасы (%s): %s\n", inputPath, err)
		return 1
	}
	return 0
}

func runAST(args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 || args[0] == "" || strings.HasPrefix(args[0], "-") {
		return usageError(stderr, "Ката: 'ast' командасына бир файл жолу талап кылынат.\n")
	}

	program, ok := parseFile(args[0], stderr)
	if !ok {
		return 1
	}

	astStr := program.String()
	if astStr != "" {
		return writeStdout(stdout, stderr, astStr+"\n")
	}
	return 0
}

func writeStdout(stdout, stderr io.Writer, content string) int {
	if _, err := io.WriteString(stdout, content); err != nil {
		fmt.Fprintf(stderr, "Чыгаруу катасы: %s\n", err)
		return 1
	}
	return 0
}

func usageError(stderr io.Writer, format string, args ...any) int {
	fmt.Fprintf(stderr, format, args...)
	printUsage(stderr)
	return 1
}

func printUsage(w io.Writer) {
	io.WriteString(w, `alipp — Кыргыз тилиндеги программалоо тили / Kyrgyz Programming Language

Колдонуу / Usage:
  alipp                                 Интерактивдүү REPL режимин ачуу / Start interactive REPL
  alipp <файл.alipp>                    Файлды аткаруу / Run an .alipp file
  alipp run <файл.alipp>                Файлды аткаруу / Run an .alipp file
  alipp compile <файл.alipp> [-o <out>] JavaScript'ке компиляциялоо / Transpile to JavaScript
  alipp fmt [-w] <файл.alipp>           Кодду форматтоо / Format an .alipp file (-w writes in place)
  alipp ast <файл.alipp>                AST түзүлүшүн көрсөтүү / Print the parsed AST
  alipp version | -v | --version        Версияны көрсөтүү / Show version
  alipp -h | --help | help              Бул жардамды көрсөтүү / Show this help message
`)
}
