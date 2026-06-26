package terminal

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type completionContext struct {
	Command     string
	Current     string
	IsFirstWord bool
	Previous    string
	Start       int
	End         int
}

type span struct {
	start, end int
}

func (t *Terminal) handleAutocomplete() {

	cx := analyzeLine(t.lineBuf, t.cursorPos)

	completions, word, start, err := t.gatherCompletions(cx)
	end := cx.End

	if err != nil {
		fmt.Fprint(os.Stdout, bell())
		return
	}

	var matches []string
	for _, completion := range completions {
		if strings.HasPrefix(completion, word) {
			matches = append(matches, completion)
		}
	}

	if len(matches) == 0 {
		fmt.Fprint(os.Stdout, bell())
		return
	}

	if len(matches) == 1 {
		completion := matches[0]

		if !strings.HasSuffix(completion, "/") {
			completion += " "
		}

		t.insertCompletion(start, end, []rune(completion))
		return
	}

	commonPrefix := []rune(matches[0])
	for _, match := range matches[1:] {
		runes := []rune(match)
		for i := range commonPrefix {
			if len(runes) <= i || commonPrefix[i] != runes[i] {
				commonPrefix = commonPrefix[:i]
				break
			}
		}
	}

	if len(commonPrefix) > len(word) {
		t.insertCompletion(start, end, commonPrefix)
		return
	}

	if !t.tabPressed {
		t.tabPressed = true
		fmt.Fprint(os.Stdout, bell())
		return
	}

	slices.Sort(matches)

	t.displayCompletions(matches)
}

func (t *Terminal) gatherCompletions(cx completionContext) (completions []string, word string, start int, err error) {
	word = cx.Current
	start = cx.Start

	if cx.IsFirstWord {
		completions = t.config.GetCompletions()
		return
	}

	if t.config.CompletionRegistry.Has(cx.Command) {
		completions, err = t.config.CompletionRegistry.GetCompletions(string(t.lineBuf), cx.Command, cx.Current, cx.Previous, t.cursorPos)

		return
	}

	var dir string
	dir, word = filepath.Split(word)
	start += len([]rune(dir))
	if dir == "" {
		dir = "."
	}
	if c, err := getFileNameCompletions(dir); err == nil {
		completions = c
	}

	return
}

func (t *Terminal) insertCompletion(start int, end int, completion []rune) {
	t.lineBuf = slices.Replace(t.lineBuf, start, end, completion...)
	t.cursorPos = start + len(completion)
	t.drawLineBuffer()
}

func (t *Terminal) displayCompletions(completions []string) {
	var buf strings.Builder
	buf.WriteString("\r\n")
	for _, completion := range completions {
		buf.WriteString(completion)
		buf.WriteString("  ")
	}
	buf.WriteString("\r\n")

	fmt.Fprint(os.Stdout, buf.String())
	t.drawLineBuffer()
}

func analyzeLine(line []rune, cursorPos int) completionContext {
	context := completionContext{}
	spans := make([]span, 0)

	start := -1
	for i, c := range line {
		if c == ' ' {
			if start >= 0 {
				spans = append(spans, span{start, i})
				start = -1
			}
		} else {
			if start < 0 {
				start = i
			}
		}
	}

	if start >= 0 {
		spans = append(spans, span{start, len(line)})
	}

	cursorMatched := false
	for i, span := range spans {
		// Find the word that the users cursor is currently on
		if span.start <= cursorPos && span.end >= cursorPos {
			cursorMatched = true
			context.Command = string(line[spans[0].start:spans[0].end])
			context.Current = string(line[span.start:span.end])
			context.Start = span.start
			context.End = span.end

			if i == 0 {
				context.IsFirstWord = true
			} else {
				context.Previous = string(line[spans[i-1].start:spans[i-1].end])
			}

			break
		}
	}

	// If no word matched against the users cursor he's writing a new word
	if !cursorMatched && len(spans) > 0 {
		context.Command = string(line[spans[0].start:spans[0].end])
		context.Current = ""
		prevIndex := -1
		for i, span := range spans {
			if span.end <= cursorPos {
				prevIndex = i
			} else {
				break
			}
		}
		if prevIndex >= 0 {
			context.Previous = string(line[spans[prevIndex].start:spans[prevIndex].end])
		}
		context.Start = cursorPos
		context.End = cursorPos
	}

	// If user entered no words
	if len(spans) == 0 {
		context.IsFirstWord = true
		context.Start = cursorPos
		context.End = cursorPos
	}

	return context
}

func getFileNameCompletions(dir string) ([]string, error) {
	var completions []string

	c, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	for _, entry := range c {
		name := entry.Name()
		if entry.IsDir() {
			name += string(os.PathSeparator)
		}
		completions = append(completions, name)
	}

	return completions, nil
}
