package terminal

import (
	"bytes"
	"io"
)

type RawWriter struct {
	W io.Writer
}

func (rw RawWriter) Write(p []byte) (int, error) {
	replaced := bytes.ReplaceAll(p, []byte("\n"), []byte("\r\n"))
	_, err := rw.W.Write(replaced)
	return len(p), err
}
