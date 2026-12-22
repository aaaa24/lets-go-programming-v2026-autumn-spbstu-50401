package db_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"

	"github.com/aaaa24/task-6/internal/db"
)

func TestGetNames(t *testing.T) {
	testNames(t, db.DBService.GetNames, "SELECT name FROM users", []string{"Anna", "Ivan", "Anna"})
}

func TestGetUniqueNames(t *testing.T) {
	testNames(t, db.DBService.GetUniqueNames, "SELECT DISTINCT name FROM users", []string{"Anna", "Ivan"})
}

func testNames(t *testing.T, getNames func(db.DBService) ([]string, error), query string, names []string) {
	t.Helper()

	queryErr := errors.New("query failed")
	rowErr := errors.New("read failed")
	rows := sqlmock.NewRows([]string{"name"})
	for _, name := range names {
		rows.AddRow(name)
	}

	testCases := []struct {
		name        string
		rows        *sqlmock.Rows
		expected    []string
		expectedErr error
		scanError   bool
	}{
		{name: "success", rows: rows, expected: names},
		{name: "empty result", rows: sqlmock.NewRows([]string{"name"})},
		{name: "query error", expectedErr: queryErr},
		{name: "scan error", scanError: true, rows: sqlmock.NewRows([]string{"name"}).AddRow(nil)},
		{
			name:        "row error",
			rows:        sqlmock.NewRows([]string{"name"}).AddRow("Anna").AddRow("Ivan").RowError(1, rowErr),
			expectedErr: rowErr,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mockDB, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
			if err != nil {
				t.Fatal(err)
			}
			defer mockDB.Close()

			expectation := mock.ExpectQuery(query)
			if tc.rows == nil {
				expectation.WillReturnError(tc.expectedErr)
			} else {
				expectation.WillReturnRows(tc.rows).RowsWillBeClosed()
			}

			result, err := getNames(db.New(mockDB))
			if tc.scanError {
				if err == nil || !strings.HasPrefix(err.Error(), "rows scanning:") {
					t.Errorf("expected scan error, got %v", err)
				}
			} else if !errors.Is(err, tc.expectedErr) {
				t.Errorf("expected error %v, got %v", tc.expectedErr, err)
			}

			if !slices.Equal(result, tc.expected) {
				t.Errorf("expected names %v, got %v", tc.expected, result)
			}

			if err := mock.ExpectationsWereMet(); err != nil {
				t.Error(err)
			}
		})
	}
}
