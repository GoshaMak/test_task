package common

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// must be created via NewWeekday
type Weekday int

const (
	Monday Weekday = iota + 1
	Tuesday
	Wednesday
	Thursday
	Friday
	Saturday
	Sunday
)

func NewWeekday(v int) (Weekday, error) {
	day := Weekday(v)
	if err := day.Validate(); err != nil {
		return 0, fmt.Errorf("unknown")
	}
	return day, nil
}

func (d Weekday) String() string {
	if err := d.Validate(); err != nil {
		return "unknown"
	}
	return [...]string{"1", "2", "3", "4", "5", "6", "7"}[d-1]
}

func (d Weekday) Validate() error {
	if d < Monday || d > Sunday {
		return fmt.Errorf("invalid weekday")
	}
	return nil
}

func (d *Weekday) UnmarshalJSON(data []byte) error {
	if d == nil {
		return fmt.Errorf("nil pointer")
	}

	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	s = strings.TrimSpace(s)

	num, err := strconv.Atoi(s)
	if err != nil {
		return err
	}

	day, err := NewWeekday(num)
	if err != nil {
		return err
	}

	*d = day
	return nil
}

func (d Weekday) MarshalJSON() ([]byte, error) {
	if err := d.Validate(); err != nil {
		return nil, err
	}
	return json.Marshal(d.String())
}
