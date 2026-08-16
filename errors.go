package tempvolume

import "errors"

var (
	ErrInvalidVolume = errors.New("invalid temporary volume")
	ErrVolumeMissing = errors.New("temporary volume not found")
	ErrNoCapacity    = errors.New("no temporary volume has enough capacity")
	ErrQuotaExceeded = errors.New("temporary volume quota exceeded")
	ErrInvalidLease  = errors.New("invalid temporary volume lease")
	ErrMountConflict = errors.New("temporary volume mount path is occupied")
)
