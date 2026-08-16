package tempvolume

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

func TestAcquireMountReleaseLifecycle(t *testing.T) {
	now := time.Unix(100, 0)
	service := NewService(func() time.Time { return now })
	service.SetQuota("worker", 100)
	if err := service.Provision(context.Background(), Volume{ID: "vol-1", CapacityMB: 64}); err != nil {
		t.Fatal(err)
	}
	lease, err := service.Acquire(context.Background(), "worker", 32, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := service.Mount(context.Background(), lease, "/tmp/job-1"); err != nil {
		t.Fatal(err)
	}
	if err := service.Release(context.Background(), lease); err != nil {
		t.Fatal(err)
	}
	volume, err := service.Volume(context.Background(), lease.VolumeID)
	if err != nil {
		t.Fatal(err)
	}
	if volume.State != StateAvailable || volume.Owner != "" {
		t.Fatalf("unexpected released volume: %+v", volume)
	}
}

func TestExpiredLeaseIsSweptAndUnmounted(t *testing.T) {
	now := time.Unix(200, 0)
	service := NewService(func() time.Time { return now })
	if err := service.Provision(context.Background(), Volume{ID: "vol-2", CapacityMB: 32}); err != nil {
		t.Fatal(err)
	}
	lease, err := service.Acquire(context.Background(), "worker", 16, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if err := service.Mount(context.Background(), lease, "/tmp/job-2"); err != nil {
		t.Fatal(err)
	}
	now = now.Add(2 * time.Second)
	released, err := service.Sweep(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(released) != 1 || released[0] != lease.VolumeID {
		t.Fatalf("unexpected sweep result: %v", released)
	}
}

// TestReleaseWithStaleLeaseKeepsValidMount guards against the regression where
// a rejected release tore down a currently valid mount: an old worker that
// presents a stale lease token must be refused without altering the volume's
// mount path, state, or quota. The current lease must remain fully usable.
func TestReleaseWithStaleLeaseKeepsValidMount(t *testing.T) {
	now := time.Unix(300, 0)
	service := NewService(func() time.Time { return now })
	service.SetQuota("worker", 100)
	if err := service.Provision(context.Background(), Volume{ID: "vol-3", CapacityMB: 64}); err != nil {
		t.Fatal(err)
	}
	// A second available volume lets us probe that the worker's quota was not
	// freed by the rejected release.
	if err := service.Provision(context.Background(), Volume{ID: "vol-4", CapacityMB: 64}); err != nil {
		t.Fatal(err)
	}

	// The currently valid lease takes the volume and mounts it.
	current, err := service.Acquire(context.Background(), "worker", 32, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := service.Mount(context.Background(), current, "/tmp/job-current"); err != nil {
		t.Fatal(err)
	}

	// A caller (an old worker) presenting a stale, non-matching lease token must
	// be rejected with ErrInvalidLease.
	stale := Lease{VolumeID: current.VolumeID, Owner: current.Owner, Token: "lease-stale", Expires: current.Expires}
	if err := service.Release(context.Background(), stale); err != ErrInvalidLease {
		t.Fatalf("expected ErrInvalidLease for stale-token release, got %v", err)
	}

	// The rejected release must not have removed the current mount.
	if path, ok := service.MountPath(current.VolumeID); !ok || path != filepath.Clean("/tmp/job-current") {
		t.Fatalf("current mount disturbed by rejected release: %q present=%v", path, ok)
	}

	// The rejected release must not have changed the volume's state or lease.
	volume, err := service.Volume(context.Background(), current.VolumeID)
	if err != nil {
		t.Fatal(err)
	}
	if volume.State != StateMounted || volume.Owner != current.Owner || volume.LeaseToken != current.Token || !volume.LeaseUntil.Equal(current.Expires) {
		t.Fatalf("current volume state disturbed by rejected release: %+v", volume)
	}

	// The rejected release must not have freed the worker's quota: with 64MB
	// already committed against a 100MB limit, acquiring another 64MB volume
	// must still be refused.
	if _, err := service.Acquire(context.Background(), "worker", 32, time.Minute); err != ErrQuotaExceeded {
		t.Fatalf("expected ErrQuotaExceeded after rejected release freed no quota, got %v", err)
	}

	// The valid lease still releases cleanly afterwards, and only then is the
	// mount removed.
	if err := service.Release(context.Background(), current); err != nil {
		t.Fatalf("current release failed after rejected attempt: %v", err)
	}
	if _, ok := service.MountPath(current.VolumeID); ok {
		t.Fatalf("current mount not removed by valid release")
	}
	released, err := service.Volume(context.Background(), current.VolumeID)
	if err != nil {
		t.Fatal(err)
	}
	if released.State != StateAvailable || released.Owner != "" {
		t.Fatalf("valid release did not return volume to available: %+v", released)
	}
}
