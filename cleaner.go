package tempvolume

import (
	"context"
	"time"
)

type Cleaner struct {
	store  *Store
	mounts *MountTable
}

func NewCleaner(store *Store, mounts *MountTable) *Cleaner {
	return &Cleaner{store: store, mounts: mounts}
}

func (c *Cleaner) Sweep(ctx context.Context, now time.Time) ([]string, error) {
	volumes, err := c.store.List(ctx)
	if err != nil {
		return nil, err
	}
	released := make([]string, 0)
	for _, volume := range volumes {
		if (volume.State == StateLeased || volume.State == StateMounted) && !volume.LeaseUntil.After(now) {
			c.mounts.Unmount(volume.ID)
			volume.State = StateAvailable
			volume.Owner = ""
			volume.LeaseToken = ""
			volume.LeaseUntil = time.Time{}
			volume.UsedMB = 0
			if err := c.store.Put(ctx, volume); err != nil {
				return released, err
			}
			released = append(released, volume.ID)
		}
	}
	return released, nil
}
