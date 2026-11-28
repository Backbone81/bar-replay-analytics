package report

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Duration is a span of game time, or a point in the game as the span since its start. JSON writes it as
// minutes:seconds, like "60:33", the way players give timings.
type Duration time.Duration

// frameDuration returns the game time of frame.
func frameDuration(frame int32) Duration {
	return Duration(time.Duration(frame) * time.Second / GameSpeed)
}

// String returns the duration as minutes:seconds, rounded to whole seconds, like "0:05" or "60:33". Minutes are not
// carried over into hours.
func (d Duration) String() string {
	total := int64(time.Duration(d).Round(time.Second) / time.Second)
	sign := ""
	if total < 0 {
		sign = "-"
		total = -total
	}
	return fmt.Sprintf("%s%d:%02d", sign, total/60, total%60)
}

// MarshalJSON writes the duration as a string, see String. Go would write a time.Duration as a number of nanoseconds.
func (d Duration) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.String())
}

// UnmarshalJSON reads a duration as MarshalJSON writes it, see ParseDuration.
func (d *Duration) UnmarshalJSON(data []byte) error {
	var text string
	if err := json.Unmarshal(data, &text); err != nil {
		return err
	}
	duration, err := ParseDuration(text)
	if err != nil {
		return err
	}
	*d = duration
	return nil
}

// ParseDuration parses a duration as String writes it: minutes:seconds, the minutes not carried over into hours, the
// seconds two digits below 60, like "0:05" or "60:33", with a "-" in front if negative.
func ParseDuration(text string) (Duration, error) {
	negative, unsigned := false, text
	if rest, ok := strings.CutPrefix(text, "-"); ok {
		negative, unsigned = true, rest
	}
	minutesText, secondsText, ok := strings.Cut(unsigned, ":")
	if !ok || len(secondsText) != 2 {
		return 0, fmt.Errorf("duration %q: want minutes:seconds", text)
	}
	minutes, err := strconv.ParseUint(minutesText, 10, 31)
	if err != nil {
		return 0, fmt.Errorf("duration %q: minutes: %w", text, err)
	}
	seconds, err := strconv.ParseUint(secondsText, 10, 8)
	if err != nil || seconds >= 60 {
		return 0, fmt.Errorf("duration %q: want seconds from 00 to 59", text)
	}
	duration := time.Duration(minutes)*time.Minute + time.Duration(seconds)*time.Second
	if negative {
		duration = -duration
	}
	return Duration(duration), nil
}
