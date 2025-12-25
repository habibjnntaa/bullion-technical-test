package filter

import (
	"errors"
	"time"
)

func ParseTime(date string) (time.Time, error) {
	dateTime, err := time.Parse(time.RFC3339, date)
	if err != nil {
		return time.Time{}, err
	}

	return dateTime, nil
}

func ValidationDate(start, end time.Time) (bool, error) {
	if start.Equal(end) {
		return false, errors.New("start and finish dates cannot be exactly the same")
	}
	if start.After(end) {
		return false, errors.New("start date must not exceed finish date")
	}
	return true, nil
}
