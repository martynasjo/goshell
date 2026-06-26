package tokenizer

import (
	"strings"
	"unicode/utf8"

	"github.com/martynasjo/goshell/app/variables"
)

type TokenizerState int

const (
	Default TokenizerState = iota
	NonQoutedEscape
	SingleQoute
	DoubleQoute
	DoubleQoutedEscape
	VariableExpansion
	BracedVariableExpansion
)

type Tokenizer struct {
	vr           *variables.Registry
	input        string
	state        TokenizerState
	position     int
	char         rune
	currentToken strings.Builder
	variableName strings.Builder
	tokens       []string
}

type TokenizerError struct {
	state TokenizerState
}

func (t *TokenizerError) Error() string {
	switch t.state {
	case SingleQoute:
		return "Unfinished single qoute."
	case DoubleQoute, DoubleQoutedEscape:
		return "Unfinished double qoute."
	case NonQoutedEscape:
		return "Trailing escape character."
	default:
		return "Unexpected error."
	}
}

func NewTokenizer(input string, vr *variables.Registry) *Tokenizer {
	t := &Tokenizer{
		vr:    vr,
		input: input,
	}
	t.readChar()

	// Presizing the builder
	t.currentToken.Grow(20)

	return t
}

func (t *Tokenizer) Tokenize() ([]string, error) {
	for t.char != 0 {
		switch t.state {
		case SingleQoute:
			t.handleSingleQoute()
		case DoubleQoute:
			t.handleDoubleQoute()
		case DoubleQoutedEscape:
			t.handleDoubleQoutedEscape()
		case NonQoutedEscape:
			t.handleNonQoutedEscape()
		case VariableExpansion:
			t.handleVariableExpansion()
		case BracedVariableExpansion:
			t.handleBracedVariableExpansion()
		default:
			t.handleDefault()
		}

		t.readChar()
	}

	if t.variableName.Len() > 0 {
		t.expandAndReset()
	}

	if t.state != Default {
		return nil, &TokenizerError{t.state}
	}

	if t.currentToken.Len() > 0 {
		t.finalizeToken()
	}

	return t.tokens, nil
}

func (t *Tokenizer) Reset(input string) {
	t.input = input
	t.position = 0
	t.state = Default
	t.readChar()
	// Reslice instead of allocating
	t.tokens = t.tokens[:0]
	t.currentToken.Reset()
	t.currentToken.Grow(20)
}

func (t *Tokenizer) readChar() {
	if t.position >= len(t.input) {
		t.char = 0
	} else {
		r, size := utf8.DecodeRuneInString(t.input[t.position:])
		t.char = r
		t.position += size
	}
}

func (t *Tokenizer) appendToToken(char rune) {
	t.currentToken.WriteRune(char)
}

func (t *Tokenizer) finalizeToken() {
	t.tokens = append(t.tokens, t.currentToken.String())
	t.currentToken.Reset()
}

func (t *Tokenizer) handleSingleQoute() {
	if t.char == '\'' { // exit SingleQoute mode
		t.state = Default
	} else {
		t.appendToToken(t.char)
	}
}

func (t *Tokenizer) handleDoubleQoute() {
	switch t.char {
	case '"': // exit DoubleQoute mode
		t.state = Default
	case '\\':
		t.state = DoubleQoutedEscape
	default:
		t.appendToToken(t.char)
	}
}

func (t *Tokenizer) handleDoubleQoutedEscape() {
	if t.char == '"' || t.char == '\\' {
		t.appendToToken(t.char)
	} else {
		t.appendToToken('\\')
		t.appendToToken(t.char)
	}
	t.state = DoubleQoute
}

func (t *Tokenizer) handleNonQoutedEscape() {
	t.appendToToken(t.char)
	t.state = Default
}

func (t *Tokenizer) handleVariableExpansion() {
	if t.variableName.Len() == 0 && t.char == '{' {
		t.state = BracedVariableExpansion
		return
	}

	if variables.IsValidNameRune(t.char, t.variableName.Len() == 0) {
		t.variableName.WriteRune(t.char)
		return
	}

	t.expandAndReset()
	t.handleDefault()
}

func (t *Tokenizer) handleBracedVariableExpansion() {
	if t.char == '}' {
		t.expandAndReset()
		return
	}
	t.variableName.WriteRune(t.char)
}

func (t *Tokenizer) handleDefault() {
	switch t.char {
	case '\'':
		t.state = SingleQoute
	case '"':
		t.state = DoubleQoute
	case '\\':
		t.state = NonQoutedEscape
	case '$':
		t.state = VariableExpansion
	case ' ': // if the char is space the token is finished and go to next
		if t.currentToken.Len() > 0 {
			t.finalizeToken()
		}
	default: // Otherwise append the string to current token
		t.appendToToken(t.char)
	}
}

func (t *Tokenizer) expandAndReset() {
	if val, ok := t.vr.Get(t.variableName.String()); ok {
		t.currentToken.WriteString(val)
	}
	t.variableName.Reset()
	t.state = Default
}
