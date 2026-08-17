package zoneloader

import (
	"encoding/json"
	"fmt"
	"io"
)

type Snapshot struct {
	Version int    `json:"version"`
	Zones   []Zone `json:"zones"`
}

func EncodeSnapshot(writer io.Writer, zones []Zone) error {
	copies := make([]Zone, len(zones))
	for i, zone := range zones {
		copies[i] = zone.Clone()
	}
	return json.NewEncoder(writer).Encode(Snapshot{Version: 1, Zones: copies})
}
func DecodeSnapshot(reader io.Reader) ([]Zone, error) {
	var snapshot Snapshot
	if err := json.NewDecoder(reader).Decode(&snapshot); err != nil {
		return nil, err
	}
	if snapshot.Version != 1 {
		return nil, fmt.Errorf("unsupported zone snapshot %d", snapshot.Version)
	}
	result := make([]Zone, len(snapshot.Zones))
	for i, zone := range snapshot.Zones {
		if zone.Name == "" {
			return nil, ErrInvalidZone
		}
		result[i] = zone.Clone()
	}
	return result, nil
}
