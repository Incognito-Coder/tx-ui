package service

import (
	"sort"
	"sync"
	"time"
)

const onlineActivityWindow = 20 * time.Second

var (
	onlineActivityMu sync.Mutex
	onlineLastActive = map[string]time.Time{}
)

func retainRecentlyActiveClients(emails []string, now time.Time) []string {
	onlineActivityMu.Lock()
	defer onlineActivityMu.Unlock()

	seen := make(map[string]struct{}, len(emails))
	updated := make(map[string]time.Time, len(emails)+len(onlineLastActive))
	result := make([]string, 0, len(emails)+len(onlineLastActive))
	for _, email := range emails {
		if email == "" {
			continue
		}
		if _, ok := seen[email]; ok {
			continue
		}
		seen[email] = struct{}{}
		updated[email] = now
		result = append(result, email)
	}
	for email, lastActive := range onlineLastActive {
		if now.Sub(lastActive) > onlineActivityWindow {
			continue
		}
		if _, ok := seen[email]; ok {
			continue
		}
		updated[email] = lastActive
		result = append(result, email)
	}
	onlineLastActive = updated
	sort.Strings(result)
	return result
}

func clearOnlineActivity() {
	onlineActivityMu.Lock()
	onlineLastActive = map[string]time.Time{}
	onlineActivityMu.Unlock()
}
