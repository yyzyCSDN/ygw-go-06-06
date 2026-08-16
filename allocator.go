package tempvolume

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

type Allocator struct {
	mu     sync.Mutex
	store  *Store
	quotas *QuotaBook
	now    func() time.Time
	serial atomic.Uint64
}

func NewAllocator(store *Store, quotas *QuotaBook, now func() time.Time) *Allocator {
	if now == nil {
		now = time.Now
	}
	return &Allocator{store: store, quotas: quotas, now: now}
}

func (a *Allocator) Acquire(ctx context.Context, owner string, minimumMB int64, ttl time.Duration) (Lease, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if owner == "" || minimumMB <= 0 || ttl <= 0 {
		return Lease{}, ErrInvalidLease
	}
	volumes, err := a.store.List(ctx)
	if err != nil {
		return Lease{}, err
	}
	candidates := make([]Volume, 0)
	for _, volume := range volumes {
		if volume.State == StateAvailable && volume.CapacityMB >= minimumMB {
			candidates = append(candidates, volume)
		}
	}
	if len(candidates) == 0 {
		return Lease{}, ErrNoCapacity
	}
	sort.Slice(candidates, func(i, j int) bool { return candidates[i].CapacityMB < candidates[j].CapacityMB })
	volume := candidates[0]
	if !a.quotas.Allows(owner, volume.CapacityMB, OwnerUsage(volumes, owner)) {
		return Lease{}, ErrQuotaExceeded
	}
	token := fmt.Sprintf("lease-%d", a.serial.Add(1))
	volume.State = StateLeased
	volume.Owner = owner
	volume.LeaseToken = token
	volume.LeaseUntil = a.now().Add(ttl)
	if err := a.store.Put(ctx, volume); err != nil {
		return Lease{}, err
	}
	return Lease{VolumeID: volume.ID, Owner: owner, Token: token, Expires: volume.LeaseUntil}, nil
}

func (a *Allocator) Release(ctx context.Context, lease Lease) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	volume, err := a.store.Get(ctx, lease.VolumeID)
	if err != nil {
		return err
	}
	if volume.Owner != lease.Owner || volume.LeaseToken != lease.Token || volume.State == StateAvailable {
		return ErrInvalidLease
	}
	volume.State = StateAvailable
	volume.Owner = ""
	volume.LeaseToken = ""
	volume.LeaseUntil = time.Time{}
	volume.UsedMB = 0
	return a.store.Put(ctx, volume)
}
