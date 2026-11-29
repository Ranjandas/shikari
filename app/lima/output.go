package lima

import (
	"bytes"
	"fmt"
	"io"
	"sync"
)

var outputMu sync.Mutex

// prefixWriter wraps dst and prefixes every complete line with "[prefix] ".
// A shared mutex ensures concurrent workers never interleave partial lines.
type prefixWriter struct {
	dst    io.Writer
	mu     *sync.Mutex
	prefix string
	buf    bytes.Buffer
}

func newPrefixWriter(dst io.Writer, mu *sync.Mutex, prefix string) *prefixWriter {
	return &prefixWriter{
		dst:    dst,
		mu:     mu,
		prefix: prefix,
	}
}

func (w *prefixWriter) Write(p []byte) (int, error) {
	total := len(p)
	for len(p) > 0 {
		idx := bytes.IndexByte(p, '\n')
		if idx < 0 {
			w.buf.Write(p)
			break
		}

		w.buf.Write(p[:idx+1])
		if err := w.writeLine(w.buf.Bytes()); err != nil {
			return total - len(p), err
		}
		w.buf.Reset()
		p = p[idx+1:]
	}
	return total, nil
}

// Flush writes any buffered trailing line that did not end with a newline.
func (w *prefixWriter) Flush() error {
	if w.buf.Len() == 0 {
		return nil
	}
	line := append([]byte{}, w.buf.Bytes()...)
	line = append(line, '\n')
	w.buf.Reset()
	return w.writeLine(line)
}

func (w *prefixWriter) writeLine(line []byte) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	_, err := fmt.Fprintf(w.dst, "[%s] %s", w.prefix, line)
	return err
}
