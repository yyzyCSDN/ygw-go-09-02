package zoneloader

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
)

func ParseZone(name string, reader io.Reader) (Zone, error) {
	scanner := bufio.NewScanner(reader)
	zone := Zone{Name: name}
	line := 0
	for scanner.Scan() {
		text := strings.TrimSpace(scanner.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		line++
		if line == 1 {
			if !strings.HasPrefix(text, "base=") {
				return Zone{}, fmt.Errorf("%w: missing base", ErrInvalidZone)
			}
			offset, err := parseOffset(strings.TrimPrefix(text, "base="))
			if err != nil {
				return Zone{}, err
			}
			zone.BaseOffset = offset
			continue
		}
		parts := strings.Split(text, ",")
		if len(parts) != 2 {
			return Zone{}, fmt.Errorf("%w: transition %q", ErrInvalidZone, text)
		}
		at, err := time.Parse(time.RFC3339, parts[0])
		if err != nil {
			return Zone{}, fmt.Errorf("%w: %v", ErrInvalidZone, err)
		}
		offset, err := parseOffset(parts[1])
		if err != nil {
			return Zone{}, err
		}
		zone.Transitions = append(zone.Transitions, Transition{At: at, Offset: offset})
	}
	if err := scanner.Err(); err != nil {
		return Zone{}, err
	}
	if line == 0 {
		return Zone{}, fmt.Errorf("%w: empty zone", ErrInvalidZone)
	}
	return zone, nil
}
func parseOffset(value string) (time.Duration, error) {
	sign := 1
	if strings.HasPrefix(value, "-") {
		sign = -1
		value = strings.TrimPrefix(value, "-")
	} else {
		value = strings.TrimPrefix(value, "+")
	}
	parts := strings.Split(value, ":")
	if len(parts) != 2 {
		return 0, fmt.Errorf("%w: offset", ErrInvalidZone)
	}
	hours, err1 := strconv.Atoi(parts[0])
	minutes, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || hours > 14 || minutes > 59 {
		return 0, fmt.Errorf("%w: offset", ErrInvalidZone)
	}
	return time.Duration(sign) * (time.Duration(hours)*time.Hour + time.Duration(minutes)*time.Minute), nil
}
