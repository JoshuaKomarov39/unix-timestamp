# unix-timestamp

Convert between Unix timestamps in seconds, milliseconds, microseconds, and nanoseconds and `time.Time` values, using only the Go standard library.

## Usage

```go
package main

import (
	"fmt"
	"time"

	unix_timestamp "github.com/example/unix-timestamp"
)

func main() {
	t := unix_timestamp.SecondsToTime(1_700_000_000)
	fmt.Println(t) // 2023-11-14 22:13:20 +0000 UTC

	ms := unix_timestamp.TimeToMillis(t)
	fmt.Println(ms) // 1700000000000

	parsed, err := unix_timestamp.Parse(1_500, "ms")
	if err != nil {
		panic(err)
	}
	fmt.Println(parsed) // 1970-01-01 00:00:01.5 +0000 UTC

	value, err := unix_timestamp.Format(time.Unix(1, 500_000_000).UTC(), "us")
	if err != nil {
		panic(err)
	}
	fmt.Println(value) // 1500000
}
```

## Why this exists

`time.Unix` takes seconds and nanoseconds, but wire formats and databases routinely store a single integer in milliseconds, microseconds, or nanoseconds. Converting by hand invites two bugs: overflow when multiplying a large second count, and off-by-one errors when a negative timestamp is divided. This library centralises those conversions and makes the rounding rule explicit.

The trade-off is that every conversion is integer-only and truncates toward negative infinity, matching `time.Unix`. No floating point is used, so there is no precision loss for large timestamps and no tolerance games in the tests.

## The awkward edge

Sub-second units truncate, they do not round. `TimeToMillis` of an instant at `...123.999999` milliseconds returns `...123`, not `...124`. If you need rounding, add half the unit before converting. The `Parse` and `Format` functions return `ErrUnsupportedUnit` for anything other than `"s"`, `"ms"`, `"us"`, and `"ns"`.
