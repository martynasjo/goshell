package history

import (
	"bufio"
	"os"
)

type CommandHistory struct {
	entries     []string
	cursor      int
	lastWritten int
}

func NewCommandHistory() *CommandHistory {
	h := &CommandHistory{}
	historyFileDir := os.Getenv("HISTFILE")
	if historyFileDir != "" {
		written, err := h.LoadFromFile(historyFileDir)
		if err == nil {
			h.lastWritten = written
		} else {
			return &CommandHistory{} // Return empty history if failed to load
		}
	}

	return h
}

func (h *CommandHistory) Entries() []string {
	return h.entries
}

func (h *CommandHistory) AtEnd() bool {
	return len(h.entries) == h.cursor
}

func (h *CommandHistory) Add(command string) {
	h.entries = append(h.entries, command)
	h.cursor = len(h.entries)
}

func (h *CommandHistory) Up() (string, bool) {
	if h.cursor <= 0 {
		return "", false
	}
	h.cursor--
	// fmt.Print(h.cursor)

	return h.entries[h.cursor], true
}

func (h *CommandHistory) Down() (string, bool) {
	if h.cursor >= len(h.entries)-1 {
		h.cursor = len(h.entries)
		return "", false
	}
	h.cursor++

	return h.entries[h.cursor], true
}

func (h *CommandHistory) LoadFromFile(path string) (int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()

	s := bufio.NewScanner(f)
	n := 0
	for s.Scan() {
		h.Add(s.Text())
		n++
	}

	return n, nil
}

func (h *CommandHistory) SaveToFile(path string, appendMode bool) error {
	flags := os.O_CREATE | os.O_WRONLY
	if appendMode {
		flags |= os.O_APPEND
	} else {
		flags |= os.O_TRUNC
	}

	f, err := os.OpenFile(path, flags, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	w := bufio.NewWriter(f)

	for _, entry := range h.entries[h.lastWritten:] {
		_, err := w.WriteString(entry + "\n")
		if err != nil {
			return err
		}
	}

	err = w.Flush()
	if err != nil {
		return err
	}

	h.lastWritten = len(h.entries)

	return nil
}
