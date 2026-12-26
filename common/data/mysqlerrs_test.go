package data_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/regiewby/digibank/common/data"
)

func TestTranslateMySQLError(t *testing.T) {
	tests := []struct {
		name      string
		input     error
		want      error
		retryable bool
	}{
		{
			name:  "nil returns nil",
			input: nil,
			want:  nil,
		},
		{
			name:  "sql.ErrNoRows maps to ErrRecordNotFound",
			input: sql.ErrNoRows,
			want:  data.ErrRecordNotFound,
		},
		{
			name:  "already ErrRecordNotFound stays ErrRecordNotFound",
			input: data.ErrRecordNotFound,
			want:  data.ErrRecordNotFound,
		},
		{
			name:  "gorm record not found maps to ErrRecordNotFound",
			input: errors.New("record not found"),
			want:  data.ErrRecordNotFound,
		},
		{
			name:  "MySQL 1062 maps to ErrDuplicateEntry",
			input: errors.New("Error 1062 (23000): Duplicate entry '+62881115556666' for key 'users.uk_users_phone_number'"),
			want:  data.ErrDuplicateEntry,
		},
		{
			name:  "already ErrDuplicateEntry stays ErrDuplicateEntry",
			input: data.ErrDuplicateEntry,
			want:  data.ErrDuplicateEntry,
		},
		{
			name:  "MySQL 1452 maps to ErrForeignKeyViolation",
			input: errors.New("Error 1452 (23000): Cannot add or update a child row: a foreign key constraint fails"),
			want:  data.ErrForeignKeyViolation,
		},
		{
			name:  "MySQL 1451 maps to ErrForeignKeyViolation",
			input: errors.New("Error 1451 (23000): Cannot delete or update a parent row"),
			want:  data.ErrForeignKeyViolation,
		},
		{
			name:  "MySQL 3819 maps to ErrCheckConstraintViolation",
			input: errors.New("Error 3819 (HY000): Check constraint 'chk_users_identifier' is violated."),
			want:  data.ErrCheckConstraintViolation,
		},
		{
			name:  "MySQL 1048 maps to ErrNullConstraintViolation",
			input: errors.New("Error 1048 (23000): Column 'user_id' cannot be null"),
			want:  data.ErrNullConstraintViolation,
		},
		{
			name:  "MySQL 1406 maps to ErrDataTooLong",
			input: errors.New("Error 1406 (22001): Data too long for column 'phone_number' at row 1"),
			want:  data.ErrDataTooLong,
		},
		{
			name:  "MySQL 1366 maps to ErrInvalidValue",
			input: errors.New("Error 1366 (HY000): Incorrect integer value: 'abc'"),
			want:  data.ErrInvalidValue,
		},
		{
			name:      "MySQL 1213 maps to ErrDeadlock and is retryable",
			input:     errors.New("Error 1213 (40001): Deadlock found when trying to get lock; try restarting transaction"),
			want:      data.ErrDeadlock,
			retryable: true,
		},
		{
			name:      "MySQL 1205 maps to ErrLockWaitTimeout and is retryable",
			input:     errors.New("Error 1205 (HY000): Lock wait timeout exceeded; try restarting transaction"),
			want:      data.ErrLockWaitTimeout,
			retryable: true,
		},
		{
			name:  "MySQL 1040 maps to ErrTooManyConnections",
			input: errors.New("Error 1040 (08004): Too many connections"),
			want:  data.ErrTooManyConnections,
		},
		{
			name:  "MySQL 1290 maps to ErrReadOnly",
			input: errors.New("Error 1290 (HY000): The MySQL server is running with the --read-only option"),
			want:  data.ErrReadOnly,
		},
		{
			name:  "context.DeadlineExceeded maps to ErrQueryTimeout",
			input: context.DeadlineExceeded,
			want:  data.ErrQueryTimeout,
		},
		{
			name:  "MySQL 3024 maps to ErrQueryTimeout",
			input: errors.New("Error 3024 (HY000): Query execution was interrupted, maximum statement execution time exceeded"),
			want:  data.ErrQueryTimeout,
		},
		{
			name:  "GORM duplicated key fallback",
			input: errors.New("duplicated key not allowed"),
			want:  data.ErrDuplicateEntry,
		},
		{
			name:  "GORM foreign key fallback",
			input: errors.New("violates foreign key constraint"),
			want:  data.ErrForeignKeyViolation,
		},
		{
			name:  "GORM check constraint fallback",
			input: errors.New("violates check constraint"),
			want:  data.ErrCheckConstraintViolation,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := data.TranslateMySQLError(tc.input)
			if tc.want == nil {
				if got != nil {
					t.Fatalf("expected nil, got %v", got)
				}
				return
			}
			if !errors.Is(got, tc.want) {
				t.Fatalf("expected errors.Is(got, %v) to be true, got %v", tc.want, got)
			}
			if !errors.Is(got, tc.input) {
				t.Fatalf("expected original error to remain wrapped")
			}
			if data.IsRetryable(got) != tc.retryable {
				t.Fatalf("expected IsRetryable=%v, got %v", tc.retryable, data.IsRetryable(got))
			}
		})
	}

	t.Run("IsRetryable returns false for nil", func(t *testing.T) {
		if data.IsRetryable(nil) {
			t.Fatalf("expected IsRetryable(nil) to be false")
		}
	})

	t.Run("unknown error and unrecognized MySQL code are returned unchanged", func(t *testing.T) {
		for _, orig := range []error{
			errors.New("some custom error"),
			errors.New("Error 9999 (HY000): Unknown custom error"),
		} {
			got := data.TranslateMySQLError(orig)
			if !errors.Is(got, orig) || got.Error() != orig.Error() {
				t.Fatalf("expected original error unchanged, got %v", got)
			}
		}
	})
}
