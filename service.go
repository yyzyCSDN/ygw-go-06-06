package tempvolume

import (
	"context"
	"time"
)

type Service struct {
	store     *Store
	allocator *Allocator
	mounts    *MountTable
	cleaner   *Cleaner
	journal   *Journal
	now       func() time.Time
}

func NewService(now func() time.Time) *Service {
	if now == nil {
		now = time.Now
	}
	store := NewStore()
	mounts := NewMountTable()
	quotas := NewQuotaBook()
	return &Service{store: store, allocator: NewAllocator(store, quotas, now), mounts: mounts, cleaner: NewCleaner(store, mounts), journal: &Journal{}, now: now}
}

func (s *Service) SetQuota(owner string, capacityMB int64) { s.allocator.quotas.Set(owner, capacityMB) }

func (s *Service) Provision(ctx context.Context, volume Volume) error {
	if volume.State == "" {
		volume.State = StateAvailable
	}
	if volume.CreatedAt.IsZero() {
		volume.CreatedAt = s.now()
	}
	if err := s.store.Put(ctx, volume); err != nil {
		return err
	}
	s.journal.Add(Event{VolumeID: volume.ID, Action: "provision", At: s.now()})
	return nil
}

func (s *Service) Acquire(ctx context.Context, owner string, minimumMB int64, ttl time.Duration) (Lease, error) {
	lease, err := s.allocator.Acquire(ctx, owner, minimumMB, ttl)
	if err == nil {
		s.journal.Add(Event{VolumeID: lease.VolumeID, Action: "acquire", Owner: owner, At: s.now()})
	}
	return lease, err
}

func (s *Service) Mount(ctx context.Context, lease Lease, path string) error {
	volume, err := s.store.Get(ctx, lease.VolumeID)
	if err != nil {
		return err
	}
	if volume.State != StateLeased || volume.Owner != lease.Owner || volume.LeaseToken != lease.Token || !volume.LeaseUntil.After(s.now()) {
		return ErrInvalidLease
	}
	if err := s.mounts.Mount(ctx, lease, path); err != nil {
		return err
	}
	volume.State = StateMounted
	if err := s.store.Put(ctx, volume); err != nil {
		s.mounts.Unmount(volume.ID)
		return err
	}
	s.journal.Add(Event{VolumeID: volume.ID, Action: "mount", Owner: lease.Owner, At: s.now()})
	return nil
}

func (s *Service) Release(ctx context.Context, lease Lease) error {
	// Validate and apply the lease before touching the mount table. A caller
	// presenting a stale or wrong token must be rejected with ErrInvalidLease
	// without disturbing the volume's current mount, state, or quota, so the
	// allocator's validation has to run (and succeed) first.
	if err := s.allocator.Release(ctx, lease); err != nil {
		return err
	}
	s.mounts.Unmount(lease.VolumeID)
	s.journal.Add(Event{VolumeID: lease.VolumeID, Action: "release", Owner: lease.Owner, At: s.now()})
	return nil
}

func (s *Service) Sweep(ctx context.Context) ([]string, error) {
	return s.cleaner.Sweep(ctx, s.now())
}

func (s *Service) Snapshot(ctx context.Context) (Snapshot, error) {
	volumes, err := s.store.List(ctx)
	if err != nil {
		return Snapshot{}, err
	}
	return Summarize(volumes), nil
}

func (s *Service) Volume(ctx context.Context, id string) (Volume, error) { return s.store.Get(ctx, id) }

func (s *Service) MountPath(volumeID string) (string, bool) { return s.mounts.Path(volumeID) }
