package usagesnapshot

import (
	"fmt"
	"time"

	"pmt-technical/internal/modules/usages"
)

func snapshotWindow(at time.Time, slot string) (*usages.SnapshotWindow, error) {
	var startHour, endHour, startDayOffset int
	switch slot {
	case "full":
		return nil, nil
	case "08:00":
		startHour, endHour, startDayOffset = 15, 8, -1
	case "12:00":
		startHour, endHour = 8, 12
	case "15:00":
		startHour, endHour = 12, 15
	default:
		return nil, fmt.Errorf("invalid snapshot slot %q: use full, 08:00, 12:00, or 15:00", slot)
	}

	year, month, day := at.In(wib).Date()
	end := time.Date(year, month, day, endHour, 0, 0, 0, wib)
	if end.After(at) {
		end = end.AddDate(0, 0, -1)
	}
	start := time.Date(end.Year(), end.Month(), end.Day()+startDayOffset, startHour, 0, 0, 0, wib)
	return &usages.SnapshotWindow{Start: start, End: end}, nil
}
