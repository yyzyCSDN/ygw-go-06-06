package tempvolume

import "strings"

func ValidateVolume(volume Volume) error {
	if strings.TrimSpace(volume.ID) == "" || volume.CapacityMB <= 0 || volume.UsedMB < 0 || volume.UsedMB > volume.CapacityMB {
		return ErrInvalidVolume
	}
	switch volume.State {
	case StateAvailable, StateLeased, StateMounted, StateDeleting:
	default:
		return ErrInvalidVolume
	}
	if volume.State == StateAvailable && (volume.Owner != "" || volume.LeaseToken != "" || !volume.LeaseUntil.IsZero()) {
		return ErrInvalidVolume
	}
	return nil
}
