package lima

import (
	"bytes"
	"strings"
	"sync"
	"testing"
)

func TestPrefixWriter(t *testing.T) {
	var dst bytes.Buffer
	var mu sync.Mutex

	w := newPrefixWriter(&dst, &mu, "murphy-srv-01")
	if _, err := w.Write([]byte("hello ")); err != nil {
		t.Fatal(err)
	}
	if dst.Len() != 0 {
		t.Fatalf("partial line flushed early: %q", dst.String())
	}

	if _, err := w.Write([]byte("world\nline two\ntrailing")); err != nil {
		t.Fatal(err)
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}

	want := "[murphy-srv-01] hello world\n[murphy-srv-01] line two\n[murphy-srv-01] trailing\n"
	if dst.String() != want {
		t.Errorf("output =\n%q\nwant:\n%q", dst.String(), want)
	}
}

func TestPrefixWriterConcurrent(t *testing.T) {
	var dst bytes.Buffer
	var mu sync.Mutex

	var wg sync.WaitGroup
	for _, vm := range []string{"vm-a", "vm-b", "vm-c"} {
		wg.Add(1)
		go func(name string) {
			defer wg.Done()
			w := newPrefixWriter(&dst, &mu, name)
			for i := 0; i < 20; i++ {
				_, _ = w.Write([]byte("part1-"))
				_, _ = w.Write([]byte("part2\n"))
			}
		}(vm)
	}
	wg.Wait()

	lines := strings.Split(strings.TrimSpace(dst.String()), "\n")
	if len(lines) != 60 {
		t.Fatalf("got %d lines, want 60", len(lines))
	}
	for _, line := range lines {
		if !strings.HasSuffix(line, "] part1-part2") {
			t.Errorf("interleaved line: %q", line)
		}
	}
}
