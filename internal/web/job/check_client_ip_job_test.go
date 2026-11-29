package job

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestProcessNewAccessLogLinesReadsOnlyCompleteNewLines(t *testing.T) {
	path := filepath.Join(t.TempDir(), "access.log")
	if err := os.WriteFile(path, []byte("first\npartial"), 0o600); err != nil {
		t.Fatal(err)
	}

	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	var lines []string
	offset, err := processNewAccessLogLines(file, 0, int64(len("first\npartial")), func(line string) {
		lines = append(lines, line)
	})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(lines, []string{"first"}) {
		t.Fatalf("unexpected first read lines: %v", lines)
	}

	appendFile, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := appendFile.WriteString(" tail\nsecond\n"); err != nil {
		appendFile.Close()
		t.Fatal(err)
	}
	if err := appendFile.Close(); err != nil {
		t.Fatal(err)
	}

	info, err := file.Stat()
	if err != nil {
		t.Fatal(err)
	}
	lines = nil
	offset, err = processNewAccessLogLines(file, offset, info.Size(), func(line string) {
		lines = append(lines, line)
	})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(lines, []string{"partial tail", "second"}) {
		t.Fatalf("unexpected appended lines: %v", lines)
	}

	if err := os.WriteFile(path, []byte("new\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	info, err = file.Stat()
	if err != nil {
		t.Fatal(err)
	}
	lines = nil
	_, err = processNewAccessLogLines(file, offset, info.Size(), func(line string) {
		lines = append(lines, line)
	})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(lines, []string{"new"}) {
		t.Fatalf("unexpected lines after truncation: %v", lines)
	}
}
