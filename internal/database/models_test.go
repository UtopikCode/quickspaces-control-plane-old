package database

import (
	"database/sql"
	"testing"
	"time"
)

func TestNullTimeScanAndValue(t *testing.T) {
	timeValue := time.Now()
	nullTime := NullTime(sql.NullTime{Time: timeValue, Valid: true})

	value, err := nullTime.Value()
	if err != nil {
		t.Fatalf("unexpected error from Value: %v", err)
	}
	if value == nil {
		t.Fatal("expected non-nil value for valid NullTime")
	}

	var scanned NullTime
	if err := scanned.Scan(timeValue); err != nil {
		t.Fatalf("unexpected error from Scan: %v", err)
	}
}

func TestNullStringScanAndValue(t *testing.T) {
	nullString := NullString(sql.NullString{String: "hello", Valid: true})

	value, err := nullString.Value()
	if err != nil {
		t.Fatalf("unexpected error from Value: %v", err)
	}
	if value != "hello" {
		t.Fatalf("expected value 'hello', got %v", value)
	}

	var scanned NullString
	if err := scanned.Scan("world"); err != nil {
		t.Fatalf("unexpected error from Scan: %v", err)
	}
}
