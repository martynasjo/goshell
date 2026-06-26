package terminal

import (
	"fmt"
)

func cursorMoveTo(col int) string {
	return fmt.Sprintf("\x1b[%dG", col+1)
}

func eraseLine() string {
	return "\x1b[2K"
}

func bell() string {
	return "\x07"
}
