package terminal

// import (
// 	"os"
// )

// func (t *Terminal) readInput() {
// 	buf := make([]byte, 4)

// 	for {
// 		n, err := os.Stdin.Read(buf)
// 		if err != nil {
// 			return
// 		}

// 		event, ok := parseKeyEvent(buf, n)

// 		if ok {
// 			t.events <- event
// 		}
// 	}
// }

// func parseKeyEvent(buf []byte, n int) (KeyEvent, bool) {
// 	var event KeyEvent

// 	// fmt.Print("\r\n")
// 	// for i := 0; i < n; i++ {
// 	// 	fmt.Printf("byte %d: binary=%08b decimal=%d hex=%02x char=%c\r\n", i, buf[i], buf[i], buf[i], buf[i])
// 	// }

// 	c := 0
// 	var mask byte
// 	for mask = 0b1 << 7; buf[0]&mask != 0; mask >>= 1 {
// 		c++
// 	}

// 	if c > 1 {
// 		var utf8CodePoint uint32
// 		var mask byte

// 		for i := range c {
// 			if i == 0 {
// 				mask = 0xFF >> (c + 1)
// 			} else {
// 				mask = 0xFF >> 2

// 				if buf[i]>>6 != 0b10 {
// 					break // invalid continuation byte
// 				}
// 			}

// 			dataBits := uint32(buf[i] & mask)
// 			dataBits <<= 6 * (c - i - 1)

// 			utf8CodePoint |= dataBits
// 		}

// 		event = KeyEvent{
// 			Key:  rune(utf8CodePoint),
// 			Ctrl: false,
// 		}
// 	} else {
// 		buf[0] &^= 1 << 7 // Clear the first bit in case a single continuation byte was passed

// 		if buf[0] == '\x1b' && n > 1 { // Check for multi byte escape sequences
// 			if buf[1] == '[' && n > 2 {
// 				var key rune

// 				switch buf[2] {
// 				case 'A':
// 					key = ArrowUp
// 				case 'B':
// 					key = ArrowDown
// 				case 'C':
// 					key = ArrowRight
// 				case 'D':
// 					key = ArrowLeft
// 				}

// 				if key != 0 {
// 					event = KeyEvent{
// 						Key:  key,
// 						Ctrl: false,
// 					}
// 				}
// 			}
// 		} else if buf[0] < 32 { // Control characters
// 			event = KeyEvent{
// 				Key:  rune(buf[0] | 0b01100000),
// 				Ctrl: true,
// 			}
// 		} else if buf[0] < 128 { // Printable characters
// 			event = KeyEvent{
// 				Key:  rune(buf[0]),
// 				Ctrl: false,
// 			}
// 		}
// 	}

// 	return event, event.Key != 0
// }
