package tempvolume

import (
	"context"
	"sort"
	"sync"
)

type Store struct {
	mu      sync.RWMutex
	volumes map[string]Volume
}

func NewStore() *Store { return &Store{volumes: make(map[string]Volume)} }

func (s *Store) Put(ctx context.Context, volume Volume) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := ValidateVolume(volume); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.volumes[volume.ID] = volume.Clone()
	return nil
}

func (s *Store) Get(ctx context.Context, id string) (Volume, error) {
	if err := ctx.Err(); err != nil {
		return Volume{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	volume, exists := s.volumes[id]
	if !exists {
		return Volume{}, ErrVolumeMissing
	}
	return volume.Clone(), nil
}

func (s *Store) Delete(ctx context.Context, id string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.volumes[id]; !exists {
		return ErrVolumeMissing
	}
	delete(s.volumes, id)
	return nil
}

func (s *Store) List(ctx context.Context) ([]Volume, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	volumes := make([]Volume, 0, len(s.volumes))
	for _, volume := range s.volumes {
		volumes = append(volumes, volume.Clone())
	}
	sort.Slice(volumes, func(i, j int) bool { return volumes[i].ID < volumes[j].ID })
	return volumes, nil
}
