package xray

import (
	"regexp"
	"runtime"
	"strings"
	"sync"

	"x-ui/internal/logger"
)

const maxBufferedLogLines = 300

var (
	crashRegex = regexp.MustCompile(`(?i)(panic|exception|stack trace|fatal error)`)
	logRegex   = regexp.MustCompile(`^(\d{4}/\d{2}/\d{2} \d{2}:\d{2}:\d{2}\.\d{6}) \[([^\]]+)\] (.+)$`)
)

func NewLogWriter() *LogWriter {
	return &LogWriter{
		lines: make([]string, 0, 64),
	}
}

type LogWriter struct {
	mu       sync.Mutex
	lastLine string
	lines    []string
}

func (lw *LogWriter) appendLine(line string) {
	if line == "" {
		return
	}
	lw.mu.Lock()
	if len(lw.lines) >= maxBufferedLogLines {
		copy(lw.lines, lw.lines[1:])
		lw.lines[len(lw.lines)-1] = line
	} else {
		lw.lines = append(lw.lines, line)
	}
	lw.mu.Unlock()
}

func (lw *LogWriter) setLastLine(line string) {
	lw.mu.Lock()
	lw.lastLine = line
	lw.mu.Unlock()
}

// LastLine returns the latest error/diagnostic line captured from Xray output.
func (lw *LogWriter) LastLine() string {
	if lw == nil {
		return ""
	}
	lw.mu.Lock()
	defer lw.mu.Unlock()
	return lw.lastLine
}

// RecentLines returns up to limit recent log lines captured from Xray stdout/stderr.
func (lw *LogWriter) RecentLines(limit int) []string {
	if lw == nil {
		return nil
	}
	lw.mu.Lock()
	defer lw.mu.Unlock()
	if len(lw.lines) == 0 {
		return nil
	}
	n := len(lw.lines)
	if limit > 0 && limit < n {
		start := n - limit
		out := make([]string, limit)
		copy(out, lw.lines[start:])
		return out
	}
	out := make([]string, n)
	copy(out, lw.lines)
	return out
}

func (lw *LogWriter) Write(m []byte) (n int, err error) {
	// Convert the data to a string
	message := strings.TrimSpace(string(m))
	msgLowerAll := strings.ToLower(message)

	// Suppress noisy Windows process-kill signal that surfaces as exit status 1
	if runtime.GOOS == "windows" && strings.Contains(msgLowerAll, "exit status 1") {
		return len(m), nil
	}

	// Check if the message contains a crash
	if crashRegex.MatchString(message) {
		logger.Debug("Core crash detected:\n", message)
		lw.setLastLine(message)
		for line := range strings.SplitSeq(message, "\n") {
			lw.appendLine(strings.TrimSpace(line))
		}
		err1 := writeCrashReport(m)
		if err1 != nil {
			logger.Error("Unable to write crash report:", err1)
		}
		return len(m), nil
	}

	isDebug := logger.IsDebug()
	messages := strings.SplitSeq(message, "\n")

	for msg := range messages {
		msg = strings.TrimSpace(msg)
		if msg == "" {
			continue
		}
		lw.appendLine(msg)

		matches := logRegex.FindStringSubmatch(msg)

		if len(matches) > 3 {
			level := matches[2]
			msgBody := matches[3]
			msgBodyLower := strings.ToLower(msgBody)

			if strings.Contains(msgBodyLower, "tls handshake error") ||
				strings.Contains(msgBodyLower, "connection ends") {
				if isDebug {
					logger.Debug("XRAY: " + msgBody)
				}
				lw.setLastLine("")
				continue
			}

			if strings.Contains(msgBodyLower, "failed") {
				logger.Error("XRAY: " + msgBody)
			} else {
				switch level {
				case "Debug":
					if isDebug {
						logger.Debug("XRAY: " + msgBody)
					}
				case "Info":
					logger.Info("XRAY: " + msgBody)
				case "Warning":
					logger.Warning("XRAY: " + msgBody)
				case "Error":
					logger.Error("XRAY: " + msgBody)
				default:
					if isDebug {
						logger.Debug("XRAY: " + msg)
					}
				}
			}
			lw.setLastLine("")
		} else {
			msgLower := strings.ToLower(msg)

			if strings.Contains(msgLower, "tls handshake error") ||
				strings.Contains(msgLower, "connection ends") {
				if isDebug {
					logger.Debug("XRAY: " + msg)
				}
				lw.setLastLine(msg)
				continue
			}

			if strings.Contains(msgLower, "failed") {
				logger.Error("XRAY: " + msg)
			} else {
				if isDebug {
					logger.Debug("XRAY: " + msg)
				}
			}
			lw.setLastLine(msg)
		}
	}

	return len(m), nil
}
