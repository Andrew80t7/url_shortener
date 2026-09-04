package repository

import (
	"reflect"
	"testing"
	"time"
)

type statsRowStub struct {
	values []any
	err    error
}

func (row statsRowStub) Scan(dest ...any) error {
	if row.err != nil {
		return row.err
	}
	for i, value := range row.values {
		reflect.ValueOf(dest[i]).Elem().Set(reflect.ValueOf(value))
	}
	return nil
}

func TestScanClickStats(t *testing.T) {
	lastClick := time.Date(2026, 9, 3, 12, 30, 0, 0, time.UTC)
	stats, err := scanClickStats(statsRowStub{values: []any{"Ab3xK91z", int64(152), int64(87), &lastClick}})
	if err != nil {
		t.Fatalf("scanClickStats() error = %v", err)
	}
	if stats.ShortKey != "Ab3xK91z" || stats.TotalClicks != 152 || stats.UniqueVisitors != 87 || stats.LastClickAt == nil || !stats.LastClickAt.Equal(lastClick) {
		t.Fatalf("scanClickStats() = %#v", stats)
	}
}
