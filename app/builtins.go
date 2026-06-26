package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/martynasjo/goshell/app/completions"
	"github.com/martynasjo/goshell/app/history"
	"github.com/martynasjo/goshell/app/jobs"
	"github.com/martynasjo/goshell/app/parser"
	"github.com/martynasjo/goshell/app/variables"
)

type BuiltinFn = func(parser.Command) error

var ErrExit = errors.New("exit")
var ErrCommandFailed = errors.New("command failed")

type BuiltinRegistry struct {
	commands map[string]BuiltinFn
}

func NewBuiltinRegistry() *BuiltinRegistry {
	return &BuiltinRegistry{
		commands: make(map[string]BuiltinFn),
	}
}

func (r *BuiltinRegistry) Register(name string, fn BuiltinFn) {
	r.commands[name] = fn
}

func (r *BuiltinRegistry) Get(name string) (BuiltinFn, bool) {
	fn, ok := r.commands[name]

	return fn, ok
}

func (r *BuiltinRegistry) Names() []string {
	names := make([]string, 0, len(r.commands))
	for name := range r.commands {
		names = append(names, name)
	}

	return names
}

func runExit(cmd parser.Command) error {
	return ErrExit
}

func runEcho(cmd parser.Command) error {
	fmt.Fprint(cmd.Stdout, strings.Join(cmd.Args, " "), "\n")

	return nil
}

func runPwd(cmd parser.Command) error {
	dir, err := os.Getwd()

	if err != nil {
		builtinError(cmd, "Failed to get current working directory")
		return ErrCommandFailed
	}

	wdir, err := filepath.EvalSymlinks(dir)

	if err != nil {
		builtinError(cmd, "Failed to get current working directory")
		return ErrCommandFailed
	}

	fmt.Fprintln(cmd.Stdout, wdir)

	return nil
}

func runCd(cmd parser.Command) error {
	if len(cmd.Args) < 1 {
		builtinError(cmd, "Missing argument")
		return ErrCommandFailed
	}

	destinationPath := cmd.Args[0]

	// Handle tilde as user home directory
	if destinationPath[0] == '~' {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			builtinError(cmd, "Failed to resolve home directory")
			return ErrCommandFailed
		}

		destinationPath = homeDir + destinationPath[1:]
	}

	err := os.Chdir(destinationPath)

	if err != nil {
		builtinError(cmd, fmt.Sprintf("%s: No such file or directory", destinationPath))
		return ErrCommandFailed
	}

	return nil
}

func makeJobsFn(jm *jobs.JobManager) BuiltinFn {
	return func(cmd parser.Command) error {
		jobsList := jm.List()

		for i, job := range jobsList {
			fmt.Fprint(cmd.Stdout, jobs.FormatJob(job, jobs.GetIndicator(i, len(jobsList))))
		}

		jm.Reap()

		return nil
	}
}

func makeTypeFn(r *BuiltinRegistry) BuiltinFn {
	return func(cmd parser.Command) error {
		if len(cmd.Args) < 1 {
			builtinError(cmd, "Missing argument")
			return ErrCommandFailed
		}

		target := cmd.Args[0]

		// If the command is a builtin
		if _, ok := r.Get(target); ok {
			fmt.Fprintf(cmd.Stdout, "%s is a shell builtin\n", target)
			return nil
		}

		targetPath, err := findInPath(target)

		if err != nil {
			fmt.Fprintln(cmd.Stdout, err)
			return ErrCommandFailed
		}

		fmt.Fprintln(cmd.Stdout, targetPath)

		return nil
	}
}

func makeHistoryFn(h *history.CommandHistory) BuiltinFn {
	return func(cmd parser.Command) error {
		fs := flag.NewFlagSet("history", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		readPath := fs.String("r", "", "path of history file to read")
		writePath := fs.String("w", "", "path of history file to write")
		appendPath := fs.String("a", "", "path of history file to append")

		if err := fs.Parse(cmd.Args); err != nil {
			builtinError(cmd, err.Error())
			return ErrCommandFailed
		}

		if *readPath != "" {
			if _, err := h.LoadFromFile(*readPath); err != nil {
				builtinError(cmd, fmt.Sprintf("failed to load from file %s", *readPath))
			}

			return ErrCommandFailed
		}

		if *writePath != "" {
			if err := h.SaveToFile(*writePath, false); err != nil {
				builtinError(cmd, fmt.Sprintf("failed to save to file %s", *writePath))
			}

			return ErrCommandFailed
		}

		if *appendPath != "" {
			if err := h.SaveToFile(*appendPath, true); err != nil {
				builtinError(cmd, fmt.Sprintf("failed to append to file %s", *appendPath))
			}

			return ErrCommandFailed
		}

		var commands = h.Entries()

		i := 0
		remaining := fs.Args()

		if len(remaining) > 0 {
			n, err := strconv.Atoi(remaining[0])
			if err != nil {
				builtinError(cmd, "invalid argument")
				return ErrCommandFailed
			}

			if len(commands) < n {
				n = len(commands)
			}

			i = len(commands) - n
			commands = commands[i:]
		}

		for _, command := range commands {
			fmt.Fprintf(cmd.Stdout, "    %d  %s\n", i+1, command)
			i++
		}

		return nil
	}
}

func makeCompleteFn(cr *completions.CompletionRegistry) BuiltinFn {
	return func(cmd parser.Command) error {
		fs := flag.NewFlagSet("complete", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		printSpecification := fs.String("p", "", "print completion specification")
		registerSpecification := fs.String("C", "", "register completion specification")
		removeSpecification := fs.String("r", "", "remove completion specification")

		if err := fs.Parse(cmd.Args); err != nil {
			builtinError(cmd, err.Error())
			return ErrCommandFailed
		}
		args := fs.Args()

		if *printSpecification != "" {
			if spec, ok := cr.Get(*printSpecification); ok {
				fmt.Fprintf(cmd.Stdout, "complete -C '%s' %s\n", spec, *printSpecification)
			} else {
				builtinError(cmd, fmt.Sprintf("%s: no completion specification", *printSpecification))
			}

			return nil
		}

		if *registerSpecification != "" {
			if len(args) > 0 {
				cr.Register(args[0], *registerSpecification)
			}

			return nil
		}

		if *removeSpecification != "" {
			cr.Remove(*removeSpecification)

			return nil
		}

		return nil
	}
}

func makeDeclareFn(vr *variables.Registry) BuiltinFn {
	return func(cmd parser.Command) error {
		fs := flag.NewFlagSet("declare", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		printVar := fs.String("p", "", "print variable")

		if err := fs.Parse(cmd.Args); err != nil {
			builtinError(cmd, err.Error())
			return ErrCommandFailed
		}
		args := fs.Args()

		if *printVar != "" {
			if value, ok := vr.Get(*printVar); ok {
				fmt.Fprintf(cmd.Stdout, "declare -- %s=\"%s\"\n", *printVar, value)
				return nil
			}

			builtinError(cmd, fmt.Sprintf("%s: not found", *printVar))
			return ErrCommandFailed
		}

		if len(args) == 0 {
			for name, value := range vr.List() {
				fmt.Fprintf(cmd.Stdout, "%s=\"%s\"\n", name, value)
			}

			return nil
		}

		for _, arg := range args {
			var name, value string
			values := strings.SplitN(arg, "=", 2)
			name = values[0]

			if len(values) > 1 {
				value = values[1]
			} else {
				value = ""
			}

			if !variables.IsValidName(name) {
				builtinError(cmd, fmt.Sprintf("`%s=%s': not a valid identifier", name, value))
				return ErrCommandFailed
			}

			vr.Set(name, value)
		}

		return nil
	}
}

func builtinError(cmd parser.Command, msg string) {
	fmt.Fprintf(cmd.Stderr, "%s: %s\n", cmd.Name, msg)
}
