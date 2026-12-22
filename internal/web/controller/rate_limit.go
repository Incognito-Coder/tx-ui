package controller

import (
	"sync"
	"time"
)

type loginAttempt struct {
	count        int
	windowStart  time.Time
	blockedUntil time.Time
}

type loginRateLimiter struct {
	mu          sync.Mutex
	attempts    map[string]*loginAttempt
	maxAttempts int
	window      time.Duration
	blockFor    time.Duration
}

var panelLoginLimiter = &loginRateLimiter{
	attempts:    make(map[string]*loginAttempt),
	maxAttempts: 10,
	window:      5 * time.Minute,
	blockFor:    5 * time.Minute,
}

func (l *loginRateLimiter) allow(ip string) bool {
	if ip == "" {
		ip = "unknown"
	}
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()

	entry, ok := l.attempts[ip]
	if !ok {
		return true
	}
	if !entry.blockedUntil.IsZero() {
		if now.Before(entry.blockedUntil) {
			return false
		}
		delete(l.attempts, ip)
		return true
	}
	if now.Sub(entry.windowStart) > l.window {
		delete(l.attempts, ip)
		return true
	}
	return entry.count < l.maxAttempts
}

func (l *loginRateLimiter) recordFailure(ip string) {
	if ip == "" {
		ip = "unknown"
	}
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()

	if len(l.attempts) > 1024 {
		for k, v := range l.attempts {
			if (!v.blockedUntil.IsZero() && now.After(v.blockedUntil)) ||
				(v.blockedUntil.IsZero() && now.Sub(v.windowStart) > l.window) {
				delete(l.attempts, k)
			}
		}
	}

	entry, ok := l.attempts[ip]
	if !ok || (!entry.blockedUntil.IsZero() && now.After(entry.blockedUntil)) || now.Sub(entry.windowStart) > l.window {
		entry = &loginAttempt{windowStart: now}
		l.attempts[ip] = entry
	}
	entry.count++
	if entry.count >= l.maxAttempts {
		entry.blockedUntil = now.Add(l.blockFor)
	}
}

func (l *loginRateLimiter) recordSuccess(ip string) {
	if ip == "" {
		return
	}
	l.mu.Lock()
	delete(l.attempts, ip)
	l.mu.Unlock()
}
