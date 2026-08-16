package tempvolume

import "sync"

type QuotaBook struct {
	mu     sync.RWMutex
	limits map[string]int64
}

func NewQuotaBook() *QuotaBook { return &QuotaBook{limits: make(map[string]int64)} }

func (q *QuotaBook) Set(owner string, capacityMB int64) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.limits[owner] = capacityMB
}

func (q *QuotaBook) Allows(owner string, requested, current int64) bool {
	q.mu.RLock()
	defer q.mu.RUnlock()
	limit, configured := q.limits[owner]
	return !configured || current+requested <= limit
}

func OwnerUsage(volumes []Volume, owner string) int64 {
	var used int64
	for _, volume := range volumes {
		if volume.Owner == owner && (volume.State == StateLeased || volume.State == StateMounted) {
			used += volume.CapacityMB
		}
	}
	return used
}
