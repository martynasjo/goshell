package terminal

const (
	Backspace = 0x7f
	Tab       = 0x69
)

const (
	ArrowUp rune = iota + 0x110000
	ArrowDown
	ArrowLeft
	ArrowRight
)

type Event interface {
	event()
}

type KeyEvent struct {
	Key  rune
	Ctrl bool
}

func (KeyEvent) event() {}
