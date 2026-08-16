package tempvolume

import (
	"sync"
	"time"
)

type Event struct {
	VolumeID string
	Action   string
	Owner    string
	At       time.Time
}

type Journal struct {
	mu     sync.Mutex
	events []Event
}

func (j *Journal) Add(event Event) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.events = append(j.events, event)
}

func (j *Journal) Events(volumeID string) []Event {
	j.mu.Lock()
	defer j.mu.Unlock()
	out := make([]Event, 0)
	for _, event := range j.events {
		if event.VolumeID == volumeID {
			out = append(out, event)
		}
	}
	return out
}
