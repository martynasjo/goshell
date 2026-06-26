package main

import (
	"errors"
	"fmt"
	"os/exec"
	"sync"

	"github.com/martynasjo/goshell/app/jobs"
	"github.com/martynasjo/goshell/app/parser"
)

type Runner struct {
	builtins *BuiltinRegistry
	jm       *jobs.JobManager
}

func NewRunner(r *BuiltinRegistry, jm *jobs.JobManager) *Runner {
	return &Runner{
		builtins: r,
		jm:       jm,
	}
}

func (r *Runner) Execute(pipeline parser.Pipeline) error {
	if pipeline.Background {
		return r.runBackground(pipeline)
	}

	return r.run(pipeline)
}

func (r *Runner) run(pipeline parser.Pipeline) error {
	var wg sync.WaitGroup
	commands := pipeline.Commands
	errs := make([]error, len(commands))

	for i, command := range commands {
		wg.Add(1)
		go func(idx int, c parser.Command) {
			defer wg.Done()
			errs[idx] = r.executeCommand(c)
		}(i, command)
	}
	wg.Wait()

	for _, err := range errs {
		if errors.Is(err, ErrExit) {
			return ErrExit
		}
	}

	return nil
}

func (r *Runner) runBackground(pipeline parser.Pipeline) error {
	var ecmds []*exec.Cmd
	var pids []int

	for _, cmd := range pipeline.Commands {
		ecmd := buildCommand(cmd)
		if err := ecmd.Start(); err != nil {
			fmt.Fprintf(cmd.Stderr, "%s: %v", cmd.Name, err)
			for i, ecmd := range ecmds {
				ecmd.Process.Kill()
				r.cleanup(pipeline.Commands[i])
			}

			return fmt.Errorf("Runner: failed to start pipeline")
		}

		ecmds = append(ecmds, ecmd)
		pids = append(pids, ecmd.Process.Pid)
	}

	job := r.jm.Add(pipeline.CommandString, pids)
	fmt.Fprintf(stdout, "[%d] %d\n", job.Id, job.Pids[len(job.Pids)-1])

	go func() {
		for i, ecmd := range ecmds {
			ecmd.Wait()
			r.cleanup(pipeline.Commands[i])
		}

		r.jm.SetStatus(job.Id, jobs.Done)
	}()

	return nil
}

func (r *Runner) executeCommand(cmd parser.Command) error {
	defer r.cleanup(cmd)
	if fn, ok := r.builtins.Get(cmd.Name); ok {
		return fn(cmd)
	}

	s := executeBin(cmd)
	if s != 0 {
		return fmt.Errorf("Command failed to run: %s", cmd.Name)
	}

	return nil
}

func (r *Runner) cleanup(cmd parser.Command) {
	for _, closer := range cmd.ToClose {
		if err := closer.Close(); err != nil {
			fmt.Fprintln(cmd.Stderr, err)
		}
	}
}

func executeBin(cmd parser.Command) int {
	ecmd := buildCommand(cmd)

	if err := ecmd.Run(); err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			fmt.Fprintf(cmd.Stderr, "%s: command not found\n", cmd.Name)
			return 1
		}
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return exitErr.ExitCode()
		}

		return 1
	}

	return 0
}

func buildCommand(cmd parser.Command) *exec.Cmd {
	ecmd := exec.Command(cmd.Name, cmd.Args...)
	ecmd.Stdin = cmd.Stdin
	ecmd.Stdout = cmd.Stdout
	ecmd.Stderr = cmd.Stderr

	return ecmd
}
