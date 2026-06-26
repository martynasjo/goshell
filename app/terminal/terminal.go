package terminal

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/martynasjo/goshell/app/completions"
	"github.com/martynasjo/goshell/app/history"
	"golang.org/x/term"
)

type Config struct {
	Prompt             string
	GetCompletions     func() []string
	CompletionRegistry *completions.CompletionRegistry
	History            *history.CommandHistory
}

type Terminal struct {
	config         Config
	state          *term.State
	cancel         context.CancelFunc
	events         chan Event
	lines          chan string
	lineBuf        []rune
	savedLineBuf   []rune
	cursorPos      int
	savedCursorPos int
	tabPressed     bool
}

func NewTerminal(c Config) *Terminal {
	if c.Prompt == "" {
		c.Prompt = "$ "
	}
	t := &Terminal{
		config: c,
		events: make(chan Event, 32),
		lines:  make(chan string, 10),
	}

	return t
}

func (t *Terminal) Start(ctx context.Context) (<-chan error, error) {
	err := t.enableRawMode()
	if err != nil {
		return nil, err
	}

	done := make(chan error)
	go func() {
		done <- t.run(ctx)
	}()

	return done, nil
}

func (t *Terminal) ReadLine() (string, bool) {
	t.drawLineBuffer()
	line, ok := <-t.lines

	return line, ok
}

func (t *Terminal) run(ctx context.Context) (err error) {
	defer t.disableRawMode()
	defer fmt.Fprint(os.Stdout, "\r\n")

	ctx, t.cancel = context.WithCancel(ctx)
	defer t.cancel()

	go t.readInput()

	for {
		select {
		case event := <-t.events:
			t.handleEvent(event)
		case <-ctx.Done():
			close(t.lines)
			return nil
		}
	}
}

func (t *Terminal) enableRawMode() (err error) {
	state, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		return err
	}
	t.state = state

	return nil
}

func (t *Terminal) disableRawMode() error {
	if t.state == nil {
		return nil
	}

	return term.Restore(int(os.Stdin.Fd()), t.state)
}

func (t *Terminal) handleEvent(event Event) {
	switch e := event.(type) {
	case KeyEvent:
		shouldDraw := t.handleKeyEvent(e)

		if shouldDraw {
			t.drawLineBuffer()
		}
	}
}

func (t *Terminal) handleKeyEvent(event KeyEvent) (shouldDraw bool) {
	// fmt.Println(event.Key)
	// fmt.Printf("%c", event.Key)
	if event.Key != Tab {
		t.tabPressed = false
	}

	if event.Ctrl {
		switch event.Key {
		case 'c': // Ctrl + c exit
			t.cancel()
			return false
		case 'm', 'j': // Enter
			fmt.Fprintf(os.Stdout, "\n\r")

			if len(t.lineBuf) == 0 {
				return true
			}

			line := string(t.lineBuf)
			t.lineBuf = t.lineBuf[:0]
			t.savedLineBuf = t.savedLineBuf[:0]
			t.cursorPos = 0
			t.savedCursorPos = 0
			t.lines <- line
			return false
		case 'i': // Tab
			t.handleAutocomplete()
			return false
		}
	}

	switch event.Key {
	case ArrowUp, ArrowDown:
		return t.navigateHistory(event.Key)
	case ArrowLeft, ArrowRight:
		t.moveCursor(event.Key)
		return true
	case Backspace:
		t.deleteChar()
		return true
	}

	t.insertChar(event.Key)

	return true
}

func (t *Terminal) insertChar(ch rune) {
	t.lineBuf = slices.Insert(t.lineBuf, t.cursorPos, ch)
	t.cursorPos++
}

func (t *Terminal) deleteChar() {
	if t.cursorPos > 0 {
		t.lineBuf = slices.Delete(t.lineBuf, t.cursorPos-1, t.cursorPos)
		t.cursorPos--
	}
}

func (t *Terminal) drawLineBuffer() {
	var buf strings.Builder

	buf.WriteString("\r")
	buf.WriteString(eraseLine())
	buf.WriteString(fmt.Sprintf("%s%s", t.config.Prompt, string(t.lineBuf)))
	buf.WriteString(cursorMoveTo(t.cursorPos + len(t.config.Prompt)))
	fmt.Fprint(os.Stdout, buf.String())
}

func (t *Terminal) moveCursor(key rune) {
	switch key {
	case ArrowLeft:
		if t.cursorPos > 0 {
			t.cursorPos--
		}
	case ArrowRight:
		if t.cursorPos < len(t.lineBuf) {
			t.cursorPos++
		}
	}
}

func (t *Terminal) navigateHistory(key rune) bool {
	if t.config.History == nil {
		return false
	}

	switch key {
	case ArrowUp:
		if t.config.History.AtEnd() {
			t.savedLineBuf = append([]rune{}, t.lineBuf...)
			t.savedCursorPos = t.cursorPos
		}
		if cmd, ok := t.config.History.Up(); ok {
			t.lineBuf = []rune(cmd)
			t.cursorPos = len(t.lineBuf)
			return true
		}
	case ArrowDown:
		if cmd, ok := t.config.History.Down(); ok {
			t.lineBuf = []rune(cmd)
			t.cursorPos = len(t.lineBuf)
			return true
		} else if t.savedLineBuf != nil {
			t.lineBuf = t.savedLineBuf
			t.cursorPos = t.savedCursorPos
			t.savedLineBuf = nil
			return true
		}
	}

	return false
}
