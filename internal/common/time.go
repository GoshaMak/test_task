package common

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
)

// must be created via ParseTimeHHMM
type TimeHHMM struct {
	Hour   int
	Minute int
}

var regex = regexp.MustCompile(`^([01]?[0-9]|2[0-3]):[0-5][0-9]$`)

func ParseTimeHHMM(s string) (TimeHHMM, error) {
	if !regex.MatchString(s) {
		return TimeHHMM{}, fmt.Errorf("invalid string format")
	}

	hour, err := strconv.Atoi(s[:len(s)-3])
	if err != nil {
		return TimeHHMM{}, err
	}

	minute, err := strconv.Atoi(s[len(s)-2:])
	if err != nil {
		return TimeHHMM{}, err
	}

	t := TimeHHMM{
		Hour:   hour,
		Minute: minute,
	}

	if err := t.Validate(); err != nil {
		return TimeHHMM{}, err
	}

	return t, nil
}

func (t TimeHHMM) Validate() error {
	if t.Hour < 0 || t.Hour > 23 {
		return fmt.Errorf("invalid hour")
	}
	if t.Minute < 0 || t.Minute > 59 {
		return fmt.Errorf("invalid minute")
	}
	return nil
}

func (t TimeHHMM) String() string {
	return fmt.Sprintf("%02d:%02d", t.Hour, t.Minute)
}

func (t *TimeHHMM) UnmarshalJSON(data []byte) error {
	if t == nil {
		return fmt.Errorf("nil pointer")
	}

	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}

	parsed, err := ParseTimeHHMM(s)
	if err != nil {
		return err
	}

	*t = parsed
	return nil
}

func (t TimeHHMM) MarshalJSON() ([]byte, error) {
	if err := t.Validate(); err != nil {
		return nil, err
	}
	return json.Marshal(t.String())
}

func (t TimeHHMM) Before(o TimeHHMM) bool {
	return t.Hour < o.Hour || (t.Hour == o.Hour && t.Minute < o.Minute)
}

func (t TimeHHMM) After(o TimeHHMM) bool {
	return t.Hour > o.Hour || (t.Hour == o.Hour && t.Minute > o.Minute)
}

func (t TimeHHMM) Equal(other TimeHHMM) bool {
	return t.Hour == other.Hour && t.Minute == other.Minute
}

func (t TimeHHMM) TotalMinutes() int {
	return t.Hour*60 + t.Minute
}
