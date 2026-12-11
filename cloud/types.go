package cloud

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

type Precision interface {
	Precision() uint64
}

type Price struct{}

func (p Price) Precision() uint64 {
	return 2 //nolint:mnd //constant
}

type Quantity struct{}

func (q Quantity) Precision() uint64 {
	return 3 //nolint:mnd //constant
}

type Percent struct{}

func (d Percent) Precision() uint64 {
	return 5 //nolint:mnd //constant
}

// Decimal represents a fixed‑point decimal stored as a scaled int64 using the provided precision.
type Decimal[T Precision] struct {
	p T
	v int64
}

// MarshalJSON converts the Decimal to a JSON string.
func (d Decimal[T]) MarshalJSON() ([]byte, error) {
	precision := d.p.Precision()
	divider := math.Pow10(int(precision)) //nolint:gosec //acceptable

	high := d.v / int64(divider)
	low := d.v % int64(divider)

	return fmt.Appendf(nil, "%d.%0"+strconv.FormatUint(precision, 10)+"d", high, low), nil
}

// UnmarshalJSON parses a JSON string into a Decimal.
func (d *Decimal[T]) UnmarshalJSON(data []byte) error {
	precision := d.p.Precision()
	multiplier := int64(math.Pow10(int(precision))) //nolint:gosec //acceptable

	s := string(data)
	highStr, lowStr, found := strings.Cut(s, ".")
	if !found {
		v, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return fmt.Errorf("failed to parse decimal: %w", err)
		}

		*d = Decimal[T]{p: d.p, v: v * multiplier}
		return nil
	}

	high, err := strconv.ParseInt(highStr, 10, 64)
	if err != nil {
		return fmt.Errorf("failed to parse decimal: %w", err)
	}

	low, err := strconv.ParseInt(lowStr, 10, 64)
	if err != nil {
		return fmt.Errorf("failed to parse decimal: %w", err)
	}

	*d = Decimal[T]{p: d.p, v: high*multiplier + low}
	return nil
}

// EvotorTime wraps [time.Time] with Evotor Cloud timestamp decoding.
type EvotorTime struct{ time.Time }

// UnmarshalJSON decodes Cloud timestamps with +0000 offsets and RFC3339.
func (t *EvotorTime) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return fmt.Errorf("decode cloud time: %w", err)
	}
	if value == "" {
		t.Time = time.Time{}
		return nil
	}

	parsed, err := time.Parse("2006-01-02T15:04:05.999-0700", value)
	if err == nil {
		t.Time = parsed
		return nil
	}

	parsed, err = time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return fmt.Errorf("parse cloud time: %w", err)
	}
	t.Time = parsed

	return nil
}
