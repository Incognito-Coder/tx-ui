package job

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"x-ui/internal/database"
	"x-ui/internal/database/model"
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

func TestHasLimitIpEnabledInboundsOnly(t *testing.T) {
	dbDir := t.TempDir()
	t.Setenv("XUI_DB_FOLDER", dbDir)
	if err := database.InitDB(filepath.Join(dbDir, "x-ui.db")); err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}
	t.Cleanup(func() {
		_ = database.CloseDB()
	})

	db := database.GetDB()
	j := NewCheckClientIpJob()

	// No inbounds -> false
	if j.hasLimitIp() {
		t.Fatalf("expected hasLimitIp() == false with no inbounds")
	}

	// Enabled inbound with limitIp=0 -> false
	if err := db.Create(&model.Inbound{
		UserId:   1,
		Remark:   "zero-limit",
		Enable:   true,
		Port:     10001,
		Protocol: "vless",
		Settings: `{"clients":[{"email":"a@test","limitIp":0}]}`,
		Tag:      "inbound-10001",
	}).Error; err != nil {
		t.Fatalf("insert zero-limit inbound: %v", err)
	}
	if j.hasLimitIp() {
		t.Fatalf("expected hasLimitIp() == false when limitIp is 0")
	}

	// Disabled inbound with limitIp > 0 should be ignored
	disabled := &model.Inbound{
		UserId:   1,
		Remark:   "disabled-limit",
		Enable:   true,
		Port:     10002,
		Protocol: "vless",
		Settings: `{"clients":[{"email":"b@test","limitIp":3}]}`,
		Tag:      "inbound-10002",
	}
	if err := db.Create(disabled).Error; err != nil {
		t.Fatalf("insert disabled inbound: %v", err)
	}
	if err := db.Model(disabled).Update("enable", false).Error; err != nil {
		t.Fatalf("disable inbound: %v", err)
	}
	if j.hasLimitIp() {
		t.Fatalf("expected hasLimitIp() == false for disabled inbound")
	}

	// Enabled inbound with limitIp > 0 -> true
	if err := db.Create(&model.Inbound{
		UserId:   1,
		Remark:   "active-limit",
		Enable:   true,
		Port:     10003,
		Protocol: "vless",
		Settings: `{"clients":[{"email":"c@test","limitIp":2}]}`,
		Tag:      "inbound-10003",
	}).Error; err != nil {
		t.Fatalf("insert active inbound: %v", err)
	}
	if !j.hasLimitIp() {
		t.Fatalf("expected hasLimitIp() == true when enabled inbound has limitIp > 0")
	}
}
