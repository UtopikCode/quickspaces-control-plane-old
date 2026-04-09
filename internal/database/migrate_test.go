package database

import (
	"context"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestMigrateAppliesMigrations(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer func() {
		_ = db.Close()
	}()

	mock.ExpectExec(regexp.QuoteMeta(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			id SERIAL PRIMARY KEY,
			version INT UNIQUE NOT NULL,
			applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`)).WillReturnResult(sqlmock.NewResult(1, 1))

	for version := 1; version <= 9; version++ {
		mock.ExpectQuery(regexp.QuoteMeta(`SELECT COUNT(*) FROM schema_migrations WHERE version = $1`)).
			WithArgs(version).
			WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

		switch version {
		case 1:
			mock.ExpectExec(regexp.QuoteMeta(schemaMigration001)).
				WillReturnResult(sqlmock.NewResult(1, 1))
		case 2:
			mock.ExpectExec(regexp.QuoteMeta(schemaMigration002)).
				WillReturnResult(sqlmock.NewResult(1, 1))
		case 3:
			mock.ExpectExec(regexp.QuoteMeta(schemaMigration003)).
				WillReturnResult(sqlmock.NewResult(1, 1))
		case 4:
			mock.ExpectExec(regexp.QuoteMeta(schemaMigration004)).
				WillReturnResult(sqlmock.NewResult(1, 1))
		case 5:
			mock.ExpectExec(regexp.QuoteMeta(schemaMigration005)).
				WillReturnResult(sqlmock.NewResult(1, 1))
		case 6:
			mock.ExpectExec(regexp.QuoteMeta(schemaMigration006)).
				WillReturnResult(sqlmock.NewResult(1, 1))
		case 7:
			mock.ExpectExec(regexp.QuoteMeta(schemaMigration007)).
				WillReturnResult(sqlmock.NewResult(1, 1))
		case 8:
			mock.ExpectExec(regexp.QuoteMeta(schemaMigration008)).
				WillReturnResult(sqlmock.NewResult(1, 1))
		case 9:
			mock.ExpectExec(regexp.QuoteMeta(schemaMigration009)).
				WillReturnResult(sqlmock.NewResult(1, 1))
		}

		mock.ExpectExec(regexp.QuoteMeta(`INSERT INTO schema_migrations (version) VALUES ($1)`)).
			WithArgs(version).
			WillReturnResult(sqlmock.NewResult(1, 1))
	}

	if err := Migrate(context.Background(), db); err != nil {
		t.Fatalf("expected no error from Migrate, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("there were unfulfilled expectations: %v", err)
	}
}
