package bunnystorage

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// RFC3339Nano without timezone
const bunnyTimestampLayout = "2006-01-02T15:04:05.999999999"

// log and see if ArrayNumber changes
// int64 to match C# and Java SDk
type StorageObject struct {
	Guid            string    `json:"Guid"`
	StorageZoneName string    `json:"StorageZoneName"`
	Path            string    `json:"Path"`
	ObjectName      string    `json:"ObjectName"`
	Length          int64     `json:"Length"`
	ContentType     string    `json:"ContentType"`
	DateCreated     time.Time `json:"DateCreated"`
	LastChanged     time.Time `json:"LastChanged"`
	Checksum        string    `json:"Checksum"`
	IsDirectory     bool      `json:"IsDirectory"`
	ArrayNumber     int       `json:"ArrayNumber"`
	UserId          string    `json:"UserId"`
	ReplicatedZones []string  `json:"ReplicatedZones"`
	StorageZoneId   int64     `json:"StorageZoneId"`
	ServerId        int       `json:"ServerId"`
}

func (obj *StorageObject) UnmarshalJSON(data []byte) error {
	type objectAlias StorageObject
	tmp := &struct {
		*objectAlias
		LastChanged     string `json:"LastChanged"`
		DateCreated     string `json:"DateCreated"`
		ReplicatedZones string `json:"ReplicatedZones"`
	}{
		objectAlias: (*objectAlias)(obj),
	}

	if err := json.Unmarshal(data, tmp); err != nil {
		return fmt.Errorf("decoding StorageObject: %w", err)
	}

	lastChanged, err := time.Parse(bunnyTimestampLayout, tmp.LastChanged)
	if err != nil {
		return fmt.Errorf("parsing LastChanged: %w", err)
	}
	dateCreated, err := time.Parse(bunnyTimestampLayout, tmp.DateCreated)
	if err != nil {
		return fmt.Errorf("parsing DateCreated: %w", err)
	}

	obj.LastChanged = lastChanged
	obj.DateCreated = dateCreated
	obj.ReplicatedZones = strings.Split(tmp.ReplicatedZones, ",")
	return nil
}
