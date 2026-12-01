package xray

import (
	"fmt"
	"reflect"
	"sync"
	"testing"
)

func TestLogWriterRingBufferAndLastLine(t *testing.T) {
	lw := NewLogWriter()

	if _, err := lw.Write([]byte("line-1\nline-2\r\n  \nline-3\n")); err != nil {
		t.Fatalf("Write failed: %v", err)
	}

	if got := lw.LastLine(); got != "line-3" {
		t.Fatalf("LastLine() = %q, want %q", got, "line-3")
	}

	gotRecent := lw.RecentLines(2)
	wantRecent := []string{"line-2", "line-3"}
	if !reflect.DeepEqual(gotRecent, wantRecent) {
		t.Fatalf("RecentLines(2) = %v, want %v", gotRecent, wantRecent)
	}

	// Exceed ring capacity (maxLogLines = 300) and verify oldest entries roll off
	for i := 1; i <= 350; i++ {
		if _, err := lw.Write([]byte(fmt.Sprintf("entry-%03d\n", i))); err != nil {
			t.Fatalf("Write %d failed: %v", i, err)
		}
	}

	all := lw.RecentLines(0)
	if len(all) != maxBufferedLogLines {
		t.Fatalf("len(RecentLines(0)) = %d, want %d", len(all), maxBufferedLogLines)
	}
	if all[0] != "entry-051" || all[len(all)-1] != "entry-350" {
		t.Fatalf("ring buffer bounds = [%q .. %q], want [\"entry-051\" .. \"entry-350\"]", all[0], all[len(all)-1])
	}
}

func TestLogWriterConcurrentAccess(t *testing.T) {
	lw := NewLogWriter()
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 60; i++ {
				_, _ = lw.Write([]byte(fmt.Sprintf("g%d-%d\n", id, i)))
				_ = lw.LastLine()
				_ = lw.RecentLines(10)
			}
		}(g)
	}
	wg.Wait()

	if got := lw.RecentLines(5); len(got) != 5 {
		t.Fatalf("expected 5 recent lines after concurrent writes, got %d", len(got))
	}
}
