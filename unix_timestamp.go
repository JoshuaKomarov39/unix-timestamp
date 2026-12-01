package unix_timestamp

import (
	"errors"
	"time"
)

// SecondsToTime converts a Unix timestamp in seconds to a time.Time in UTC.
//
// The conversion is exact: the returned Time has zero nanoseconds. We use UTC
// rather than Local so the result does not depend on the host's timezone; a
// timestamp is an instant, and time.Time's location only affects formatting.
func SecondsToTime(sec int64) time.Time {
	return time.Unix(sec, 0).UTC()
}

// MillisToTime converts a Unix timestamp in milliseconds to a time.Time in UTC.
//
// The millisecond component is split into whole seconds and the remaining
// nanoseconds so that the full int64 range can be represented without overflow.
func MillisToTime(ms int64) time.Time {
	sec := ms / 1000
	nsec := (ms % 1000) * int64(time.Millisecond)
	return time.Unix(sec, nsec).UTC()
}

// MicrosToTime converts a Unix timestamp in microseconds to a time.Time in UTC.
//
// As with milliseconds, the value is split to keep the arithmetic within int64.
func MicrosToTime(us int64) time.Time {
	sec := us / 1_000_000
	nsec := (us % 1_000_000) * int64(time.Microsecond)
	return time.Unix(sec, nsec).UTC()
}

// NanosToTime converts a Unix timestamp in nanoseconds to a time.Time in UTC.
//
// time.Unix already normalises out-of-range nanoseconds, so no manual splitting
// is required here.
func NanosToTime(ns int64) time.Time {
	return time.Unix(0, ns).UTC()
}

// TimeToSeconds returns the Unix timestamp in seconds for t, truncated toward
// negative infinity as time.Unix does. Sub-second precision is discarded.
func TimeToSeconds(t time.Time) int64 {
	return t.Unix()
}

// TimeToMillis returns the Unix timestamp in milliseconds for t, truncated
// toward negative infinity. The nanosecond component is floored, not rounded.
func TimeToMillis(t time.Time) int64 {
	return t.Unix()*1000 + int64(t.Nanosecond()/int(time.Millisecond))
}

// TimeToMicros returns the Unix timestamp in microseconds for t, truncated
// toward negative infinity. The nanosecond component is floored, not rounded.
func TimeToMicros(t time.Time) int64 {
	return t.Unix()*1_000_000 + int64(t.Nanosecond()/int(time.Microsecond))
}

// TimeToNanos returns the Unix timestamp in nanoseconds for t.
//
// The nanosecond field of a time.Time is always in [0, 1e9), so the sum cannot
// overflow for realistic instants. For times far outside the representable
// range of Unix nanoseconds the result wraps, matching time.Unix's behaviour.
func TimeToNanos(t time.Time) int64 {
	return t.Unix()*1_000_000_000 + int64(t.Nanosecond())
}

// ErrUnsupportedUnit is returned by Parse when the unit is not one of the four
// supported strings. It is a sentinel so callers can use errors.Is.
var ErrUnsupportedUnit = errors.New("unix_timestamp: unsupported unit")

// Parse converts a Unix timestamp expressed in the given unit to a time.Time.
//
// The unit strings are "s", "ms", "us", and "ns". Anything else returns
// ErrUnsupportedUnit. Parse normalises to UTC for the same reason as the
// dedicated converters: a timestamp names an instant, not a wall-clock reading.
func Parse(value int64, unit string) (time.Time, error) {
	switch unit {
	case "s":
		return SecondsToTime(value), nil
	case "ms":
		return MillisToTime(value), nil
	case "us":
		return MicrosToTime(value), nil
	case "ns":
		return NanosToTime(value), nil
	default:
		return time.Time{}, ErrUnsupportedUnit
	}
}

// Format converts t to a Unix timestamp expressed in the given unit.
//
// The unit strings are "s", "ms", "us", and "ns". Anything else returns
// ErrUnsupportedUnit. This is the inverse of Parse for the same unit.
func Format(t time.Time, unit string) (int64, error) {
	switch unit {
	case "s":
		return TimeToSeconds(t), nil
	case "ms":
		return TimeToMillis(t), nil
	case "us":
		return TimeToMicros(t), nil
	case "ns":
		return TimeToNanos(t), nil
	default:
		return 0, ErrUnsupportedUnit
	}
}
