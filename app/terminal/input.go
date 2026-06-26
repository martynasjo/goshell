package terminal

import (
	"bufio"
	"os"
)

func (t *Terminal) readInput() {
	reader := bufio.NewReader(os.Stdin)

	for {
		r, _, err := reader.ReadRune()
		if err != nil {
			return
		}

		if r == 0x1B {
			b1, _ := reader.ReadByte()
			if b1 == '[' {
				b2, _ := reader.ReadByte()
				switch b2 {
				case 'A':
					t.events <- KeyEvent{Key: ArrowUp}
				case 'B':
					t.events <- KeyEvent{Key: ArrowDown}
				case 'C':
					t.events <- KeyEvent{Key: ArrowRight}
				case 'D':
					t.events <- KeyEvent{Key: ArrowLeft}
				}
			}
		} else if r < 32 {
			t.events <- KeyEvent{Key: r | 0x60, Ctrl: true}
		} else {
			t.events <- KeyEvent{Key: r}
		}
	}
}
