package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/martynasjo/goshell/app/completions"
	"github.com/martynasjo/goshell/app/history"
	"github.com/martynasjo/goshell/app/jobs"
	"github.com/martynasjo/goshell/app/parser"
	"github.com/martynasjo/goshell/app/terminal"
	"github.com/martynasjo/goshell/app/tokenizer"
	"github.com/martynasjo/goshell/app/variables"
)

var stderr = terminal.RawWriter{W: os.Stderr}
var stdout = terminal.RawWriter{W: os.Stdout}

func main() {
	hist := history.NewCommandHistory()
	jm := jobs.NewJobManager()
	cr := completions.NewCompletionRegistry()
	vr := variables.NewRegistry()

	builtins := NewBuiltinRegistry()
	registerBuiltins(builtins, hist, jm, cr, vr)

	ctx, cancel := context.WithCancel(context.Background())

	term := terminal.NewTerminal(terminal.Config{
		GetCompletions: func() []string {
			return getCompletions(builtins)
		},
		CompletionRegistry: cr,
		History:            hist,
	})
	done, err := term.Start(ctx)

	if err != nil {
		fmt.Println(err)
		return
	}

	runner := NewRunner(builtins, jm)

	for {
		userInput, ok := term.ReadLine()

		if !ok {
			break
		}

		tk := tokenizer.NewTokenizer(userInput, vr)
		inputTokens, err := tk.Tokenize()

		if err != nil {
			fmt.Fprintln(stderr, err)

			continue
		}

		p := parser.NewParser(inputTokens)
		pipeline, err := p.Parse()

		if err != nil {
			fmt.Fprintln(stderr, err)
			continue
		}

		hist.Add(userInput)

		err = runner.Execute(pipeline)

		reapJobs(jm)

		if errors.Is(err, ErrExit) {
			cancel()
			break
		}
	}

	<-done

	if histPath := os.Getenv("HISTFILE"); histPath != "" {
		hist.SaveToFile(histPath, true)
	}
}

func registerBuiltins(
	r *BuiltinRegistry,
	h *history.CommandHistory,
	jm *jobs.JobManager,
	cr *completions.CompletionRegistry,
	vr *variables.Registry,
) {
	r.Register("exit", runExit)
	r.Register("echo", runEcho)
	r.Register("pwd", runPwd)
	r.Register("cd", runCd)
	r.Register("jobs", makeJobsFn(jm))
	r.Register("type", makeTypeFn(r))
	r.Register("history", makeHistoryFn(h))
	r.Register("complete", makeCompleteFn(cr))
	r.Register("declare", makeDeclareFn(vr))
}

func getCompletions(r *BuiltinRegistry) []string {
	seen := make(map[string]bool)
	var matches []string
	for _, builtin := range r.Names() {
		seen[builtin] = true
		matches = append(matches, builtin)
	}

	for _, executable := range collectExecutablesInPath() {
		if !seen[executable] {
			seen[executable] = true
			matches = append(matches, executable)
		}
	}

	return matches
}

func collectExecutablesInPath() []string {
	var executables []string
	paths := strings.SplitSeq(os.Getenv("PATH"), ":")

	for path := range paths {
		entries, err := os.ReadDir(path)
		if err != nil {
			continue
		}

		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}

			fileInfo, err := entry.Info()
			if err != nil {
				continue
			}

			if fileInfo.Mode()&0111 != 0 {
				executables = append(executables, entry.Name())
			}

		}
	}

	return executables
}

func findInPath(target string) (string, error) {
	pathDirs := strings.SplitSeq(os.Getenv("PATH"), ":")

	for dir := range pathDirs {
		targetPath := dir + "/" + target

		if fileInfo, err := os.Stat(targetPath); err == nil {
			if fileInfo.Mode()&0111 != 0 {
				return targetPath, nil
			}
		}
	}

	return "", fmt.Errorf("%s: not found", target)
}

func reapJobs(jm *jobs.JobManager) {
	jobsList := jm.List()

	for i, job := range jobsList {
		if job.Status == jobs.Done {
			fmt.Fprint(stdout, jobs.FormatJob(job, jobs.GetIndicator(i, len(jobsList))))
		}
	}

	jm.Reap()
}
