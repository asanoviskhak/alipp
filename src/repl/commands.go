package repl

import (
	"fmt"
	"io"
	"strings"
	"unicode/utf8"

	"github.com/asanoviskhak/alipp/src/lexer"
	"github.com/asanoviskhak/alipp/src/token"
	"github.com/asanoviskhak/alipp/src/transpiler"
)

type command struct {
	name        string
	aliases     []string
	usage       string
	description string
	takesArg    bool
	handler     func(s *session, arg string)
}

var commands []command

func init() {
	commands = []command{
		{
			name:        ":жардам",
			aliases:     []string{":help"},
			usage:       ":жардам",
			description: "Бул жардамды көрсөтүү (:help)",
			handler:     handleHelp,
		},
		{
			name:        ":токен",
			usage:       ":токен <код>",
			description: "Кодду токендерге бөлүп көрсөтүү",
			takesArg:    true,
			handler:     handleTokenize,
		},
		{
			name:        ":js",
			usage:       ":js <код>",
			description: "Кодду JavaScript'ке которуп көрсөтүү",
			takesArg:    true,
			handler:     handleTranspile,
		},
		{
			name:        ":аст",
			usage:       ":аст <код>",
			description: "Коддун AST түзүлүшүн көрсөтүү",
			takesArg:    true,
			handler:     handleAST,
		},
		{
			name:        ":тазала",
			usage:       ":тазала",
			description: "Эс тутумдагы өзгөрмөлөрдү тазалоо",
			handler:     handleClear,
		},
	}
}

func dispatchCommand(s *session, trimmed string) bool {
	for _, cmd := range commands {
		arg, ok := matchCommand(trimmed, cmd)
		if !ok {
			continue
		}
		if cmd.takesArg && arg == "" {
			fmt.Fprintf(s.out, "Колдонуу: %s\n", cmd.usage)
			return true
		}
		cmd.handler(s, arg)
		return true
	}
	return false
}

func matchCommand(trimmed string, cmd command) (string, bool) {
	if arg, ok := matchCommandPrefix(trimmed, cmd.name, cmd.takesArg); ok {
		return arg, true
	}
	for _, alias := range cmd.aliases {
		if arg, ok := matchCommandPrefix(trimmed, alias, cmd.takesArg); ok {
			return arg, true
		}
	}
	return "", false
}

func matchCommandPrefix(trimmed, prefix string, takesArg bool) (string, bool) {
	if !takesArg {
		return "", trimmed == prefix
	}
	if trimmed == prefix || strings.HasPrefix(trimmed, prefix+" ") || strings.HasPrefix(trimmed, prefix+"\t") {
		return strings.TrimSpace(strings.TrimPrefix(trimmed, prefix)), true
	}
	return "", false
}

func printHelp(out io.Writer) {
	io.WriteString(out, "Командалар:\n")
	for _, cmd := range commands {
		writeHelpEntry(out, cmd.usage, cmd.description)
	}
	writeHelpEntry(out, EXIT_KEYWORD, "REPL'ден чыгуу")
}

func writeHelpEntry(out io.Writer, usage, description string) {
	const helpColumnWidth = 16
	pad := helpColumnWidth - utf8.RuneCountInString(usage)
	if pad < 1 {
		pad = 1
	}
	fmt.Fprintf(out, "  %s%s- %s\n", usage, strings.Repeat(" ", pad), description)
}

func handleHelp(s *session, _ string) {
	printHelp(s.out)
}

func handleClear(s *session, _ string) {
	s.resetEnv()
	io.WriteString(s.out, "Эс тутум тазаланды.\n")
}

func handleTokenize(s *session, code string) {
	l := lexer.New(code)
	for tok := l.NextToken(); tok.Type != token.EOF; tok = l.NextToken() {
		fmt.Fprintf(s.out, "%+v\n", tok)
	}
}

func handleTranspile(s *session, code string) {
	program, ok := s.parse(code)
	if !ok {
		return
	}

	js, err := transpiler.Transpile(program)
	if err != nil {
		fmt.Fprintf(s.out, "КАТАЛЫК: %s\n", err)
		return
	}
	if js != "" {
		io.WriteString(s.out, js)
		if !strings.HasSuffix(js, "\n") {
			io.WriteString(s.out, "\n")
		}
	}
}

func handleAST(s *session, code string) {
	program, ok := s.parse(code)
	if !ok {
		return
	}
	io.WriteString(s.out, program.String())
	io.WriteString(s.out, "\n")
}
