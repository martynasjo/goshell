package completions

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type CompletionRegistry struct {
	completions map[string]string
}

func NewCompletionRegistry() *CompletionRegistry {
	cr := &CompletionRegistry{
		completions: make(map[string]string),
	}

	return cr
}

func (cr *CompletionRegistry) Register(command string, path string) {
	cr.completions[command] = path
}

func (cr *CompletionRegistry) Remove(command string) {
	delete(cr.completions, command)
}

func (cr *CompletionRegistry) Has(command string) bool {
	_, ok := cr.completions[command]

	return ok
}

func (cr *CompletionRegistry) Get(command string) (string, bool) {
	spec, ok := cr.completions[command]

	return spec, ok
}

func (cr *CompletionRegistry) GetCompletions(line, command, current, previous string, cursorPos int) ([]string, error) {
	var spec string
	var candidates []string
	var ok bool

	if spec, ok = cr.completions[command]; !ok {
		return []string{}, fmt.Errorf("completion specification for %s not registered", command)
	}

	cmd := exec.Command(spec, command, current, previous)
	cmd.Env = append(os.Environ(),
		fmt.Sprintf("COMP_LINE=%s", line),
		fmt.Sprintf("COMP_POINT=%d", cursorPos))
	output, err := cmd.Output()

	if err != nil {
		return []string{}, err
	}

	for candidate := range strings.SplitSeq(string(output), "\n") {
		trimmed := strings.TrimSpace(candidate)
		if trimmed == "" {
			continue
		}

		candidates = append(candidates, trimmed)
	}

	return candidates, nil
}
