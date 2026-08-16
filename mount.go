package tempvolume

import (
	"context"
	"path/filepath"
	"strings"
	"sync"
)

type MountTable struct {
	mu       sync.Mutex
	byPath   map[string]string
	byVolume map[string]string
}

func NewMountTable() *MountTable {
	return &MountTable{byPath: make(map[string]string), byVolume: make(map[string]string)}
}

func (m *MountTable) Mount(ctx context.Context, lease Lease, path string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	path = filepath.Clean(strings.TrimSpace(path))
	if path == "." || lease.VolumeID == "" {
		return ErrInvalidLease
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if current, occupied := m.byPath[path]; occupied && current != lease.VolumeID {
		return ErrMountConflict
	}
	m.byPath[path] = lease.VolumeID
	m.byVolume[lease.VolumeID] = path
	return nil
}

func (m *MountTable) Unmount(volumeID string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	path, exists := m.byVolume[volumeID]
	if !exists {
		return false
	}
	delete(m.byVolume, volumeID)
	delete(m.byPath, path)
	return true
}

func (m *MountTable) Path(volumeID string) (string, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	path, exists := m.byVolume[volumeID]
	return path, exists
}
