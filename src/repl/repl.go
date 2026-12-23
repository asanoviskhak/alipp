package repl

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"github.com/asanoviskhak/alipp/src/ast"
	"github.com/asanoviskhak/alipp/src/evaluator"
	"github.com/asanoviskhak/alipp/src/lexer"
	"github.com/asanoviskhak/alipp/src/object"
	"github.com/asanoviskhak/alipp/src/parser"
)

const PROMPT = "киргизүү>> "
const CONT_PROMPT = "...>> "
const EXIT_KEYWORD = "чыгуу"

type session struct {
	env *object.Environment
	out io.Writer
}

func newSession(out io.Writer) *session {
	s := &session{out: out}
	s.resetEnv()
	return s
}

func (s *session) resetEnv() {
	s.env = object.NewEnvironment()
	s.env.SetOutput(s.out)
}

func (s *session) parse(src string) (*ast.Program, bool) {
	l := lexer.New(src)
	p := parser.NewParser(l)
	program := p.ParseProgram()
	if len(p.Errors()) > 0 {
		PrintParserErrors(s.out, p.Errors())
		return nil, false
	}
	return program, true
}

func (s *session) evalSource(src string) {
	program, ok := s.parse(src)
	if !ok {
		return
	}

	evaluated := evaluator.Eval(program, s.env)
	if evaluated != nil && evaluated.Type() != object.NULL_OBJ {
		io.WriteString(s.out, evaluated.Inspect())
		io.WriteString(s.out, "\n")
	}
}

func Start(in io.Reader, out io.Writer) {
	scanner := bufio.NewScanner(in)
	s := newSession(out)

	var buf strings.Builder

	for {
		if buf.Len() == 0 {
			fmt.Fprint(out, PROMPT)
		} else {
			fmt.Fprint(out, CONT_PROMPT)
		}

		if !scanner.Scan() {
			if buf.Len() > 0 {
				s.parse(buf.String())
			}
			return
		}

		line := scanner.Text()

		if buf.Len() == 0 {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" {
				continue
			}
			if trimmed == EXIT_KEYWORD {
				return
			}
			if dispatchCommand(s, trimmed) {
				continue
			}
		}

		if buf.Len() > 0 {
			buf.WriteByte('\n')
		}
		buf.WriteString(line)

		if isIncomplete(buf.String()) {
			continue
		}

		src := buf.String()
		buf.Reset()
		s.evalSource(src)
	}
}

// PrintParserErrors writes formatted syntax error diagnostics in Kyrgyz to out.
func PrintParserErrors(out io.Writer, errs []string) {
	io.WriteString(out, "Синтаксис каталары:\n")
	for _, msg := range errs {
		fmt.Fprintf(out, "\t- %s\n", msg)
	}
}
