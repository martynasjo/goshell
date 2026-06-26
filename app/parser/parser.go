package parser

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/martynasjo/goshell/app/terminal"
)

const (
	RedirectStdout = "1>"
	RedirectStderr = "2>"
	AppendStdout   = "1>>"
	AppendStderr   = "2>>"
	Pipe           = "|"
	Background     = "&"
)

type Command struct {
	Name    string
	Args    []string
	Stdin   io.Reader
	Stdout  io.Writer
	Stderr  io.Writer
	ToClose []io.Closer
}

func NewCommand() Command {
	c := Command{ // Todo: configurable writers
		Stdin:  os.Stdin,
		Stdout: terminal.RawWriter{W: os.Stdout},
		Stderr: terminal.RawWriter{W: os.Stderr},
	}

	return c
}

type Pipeline struct {
	Commands      []Command
	CommandString string
	Background    bool
}

type Parser struct {
	tokens []string
}

func NewParser(tokens []string) *Parser {
	p := &Parser{
		tokens: tokens,
	}

	return p
}

func (p Parser) Parse() (Pipeline, error) {
	tokens := p.tokens
	background := false

	if len(tokens) > 0 && tokens[len(tokens)-1] == Background {
		background = true
		tokens = tokens[:len(tokens)-1]
	}

	commandString := strings.Join(tokens, " ")
	segments := splitAtPipes(tokens)
	commands := make([]Command, len(segments))

	// fmt.Fprintln(terminal.RawWriter{W: os.Stdout}, segments)
	for i, segment := range segments {
		if len(segment) == 0 {
			return Pipeline{}, fmt.Errorf("Parse error: unexpected end of input")
		}

		commands[i] = NewCommand()
	}

	for i := 0; i < len(commands)-1; i++ {
		pipeReader, pipeWriter, err := os.Pipe()
		if err != nil {
			return Pipeline{}, fmt.Errorf("Parse error: failed to create pipe")
		}

		commands[i].Stdout = pipeWriter
		commands[i].ToClose = append(commands[i].ToClose, pipeWriter)
		commands[i+1].Stdin = pipeReader
		commands[i+1].ToClose = append(commands[i+1].ToClose, pipeReader)
	}

	for i, segment := range segments {
		// fmt.Fprintln(terminal.RawWriter{W: os.Stdout}, segment)

		commands[i].Name = segment[0]
		cmd, err := parseRedirects(commands[i], segment[1:])

		if err != nil {
			return Pipeline{}, err
		}

		commands[i] = cmd
	}

	// fmt.Fprintln(terminal.RawWriter{W: os.Stdout}, commands)

	return Pipeline{Commands: commands, CommandString: commandString, Background: background}, nil
}

func openRedirectFile(fileName string, appendMode bool) (*os.File, error) {
	fileFlag := os.O_WRONLY | os.O_CREATE
	if appendMode {
		fileFlag |= os.O_APPEND
	} else {
		fileFlag |= os.O_TRUNC
	}

	file, err := os.OpenFile(fileName, fileFlag, 0644)

	if err != nil {
		return nil, err
	}

	return file, nil
}

func splitAtPipes(tokens []string) [][]string {
	commands := make([][]string, 1)
	j := 0

	for _, token := range tokens {
		if token == Pipe {
			j++
			commands = append(commands, []string{})
		} else {
			commands[j] = append(commands[j], token)
		}
	}

	return commands
}

func parseRedirects(cmd Command, tokens []string) (Command, error) {
	for i := 0; i < len(tokens); i++ {
		token := tokens[i]

		var target *io.Writer
		var appendMode bool

		switch token {
		case RedirectStdout, ">":
			target = &cmd.Stdout
		case RedirectStderr:
			target = &cmd.Stderr
		case AppendStdout, ">>":
			target = &cmd.Stdout
			appendMode = true
		case AppendStderr:
			target = &cmd.Stderr
			appendMode = true
		}

		if target != nil {
			if i+1 >= len(tokens) {
				return Command{}, fmt.Errorf("Parse error on: %s", tokens[i])
			}

			file, err := openRedirectFile(tokens[i+1], appendMode)

			if err != nil {
				return Command{}, err
			}

			// Skip a token if the output redirection did not throw an error
			i++
			*target = file
			cmd.ToClose = append(cmd.ToClose, file)
		} else {
			cmd.Args = append(cmd.Args, token)
		}
	}

	return cmd, nil
}
