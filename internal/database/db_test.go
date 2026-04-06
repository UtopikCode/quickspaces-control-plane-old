package database

import "testing"

func TestOpenInvalidDSN(t *testing.T) {
	_, err := Open("invalid-dsn")
	if err == nil {
		t.Fatal("expected error when opening database with invalid DSN")
	}
}
