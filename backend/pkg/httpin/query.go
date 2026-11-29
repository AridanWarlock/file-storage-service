package httpin

import (
	"fmt"
	"net/url"
	"strconv"
	"time"
)

func ParseTime(values url.Values, name string) (*time.Time, error) {
	if !values.Has(name) {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339, values.Get(name))
	if err != nil {
		return nil, fmt.Errorf("parse %s as RFC3339: %w", name, err)
	}
	return &t, nil
}

func ParseUint(values url.Values, name string, bits int) (*uint64, error) {
	if !values.Has(name) {
		return nil, nil
	}
	value, err := strconv.ParseUint(values.Get(name), 10, bits)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", name, err)
	}
	return &value, nil
}

func ParseInt64(values url.Values, name string) (*int64, error) {
	if !values.Has(name) {
		return nil, nil
	}
	value, err := strconv.ParseInt(values.Get(name), 10, 64)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", name, err)
	}
	return &value, nil
}
