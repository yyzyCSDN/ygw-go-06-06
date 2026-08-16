package tempvolume

import "time"

type State string

const (
	StateAvailable State = "available"
	StateLeased    State = "leased"
	StateMounted   State = "mounted"
	StateDeleting  State = "deleting"
)

type Volume struct {
	ID         string            `json:"id"`
	CapacityMB int64             `json:"capacity_mb"`
	UsedMB     int64             `json:"used_mb"`
	State      State             `json:"state"`
	Owner      string            `json:"owner,omitempty"`
	LeaseToken string            `json:"lease_token,omitempty"`
	LeaseUntil time.Time         `json:"lease_until,omitempty"`
	Labels     map[string]string `json:"labels,omitempty"`
	CreatedAt  time.Time         `json:"created_at"`
}

func (v Volume) Clone() Volume {
	if v.Labels != nil {
		labels := v.Labels
		v.Labels = make(map[string]string, len(labels))
		for key, value := range labels {
			v.Labels[key] = value
		}
	}
	return v
}

type Lease struct {
	VolumeID string
	Owner    string
	Token    string
	Expires  time.Time
}
