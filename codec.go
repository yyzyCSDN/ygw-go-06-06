package tempvolume

import (
	"encoding/json"
	"fmt"
)

func EncodeVolumes(volumes []Volume) ([]byte, error) {
	data, err := json.MarshalIndent(volumes, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode temporary volumes: %w", err)
	}
	return data, nil
}

func DecodeVolumes(data []byte) ([]Volume, error) {
	var volumes []Volume
	if err := json.Unmarshal(data, &volumes); err != nil {
		return nil, fmt.Errorf("decode temporary volumes: %w", err)
	}
	for _, volume := range volumes {
		if err := ValidateVolume(volume); err != nil {
			return nil, err
		}
	}
	return volumes, nil
}
