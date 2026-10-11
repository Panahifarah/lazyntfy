package ntfy

import (
	"bufio"
	"io"
)

func newScanner(r io.Reader) *bufio.Scanner {
	sc := bufio.NewScanner(r)
	buf := make([]byte, 64*1024)
	sc.Buffer(buf, 10*1024*1024)
	return sc
}
