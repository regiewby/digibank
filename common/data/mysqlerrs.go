package data

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Domain-agnostic data-layer sentinel errors shared across Digibank services.
var (
	// Query & constraint errors.
	ErrRecordNotFound           = errors.New("record not found")
	ErrDuplicateEntry           = errors.New("duplicate entry")
	ErrForeignKeyViolation      = errors.New("foreign key constraint violation")
	ErrCheckConstraintViolation = errors.New("check constraint violation")
	ErrNullConstraintViolation  = errors.New("null constraint violation")
	ErrDataTooLong              = errors.New("data too long for column")
	ErrInvalidValue             = errors.New("invalid column value")

	// Concurrency & locking errors.
	ErrDeadlock        = errors.New("database deadlock detected")
	ErrLockWaitTimeout = errors.New("database lock wait timeout")
	ErrOptimisticLock  = errors.New("optimistic lock conflict")

	// Availability & infrastructure errors.
	ErrTooManyConnections = errors.New("too many database connections")
	ErrReadOnly           = errors.New("database is in read-only mode")
	ErrQueryTimeout       = errors.New("database query timeout")
)

// Standard MySQL server error numbers.
const (
	MySQLCodeTooManyConnections      = 1040
	MySQLCodeBadNull                 = 1048
	MySQLCodeDuplicateEntry          = 1062
	MySQLCodeLockWaitTimeout         = 1205
	MySQLCodeDeadlock                = 1213
	MySQLCodeOptionPreventsStmt      = 1290
	MySQLCodeTruncatedWrongValue     = 1292
	MySQLCodeQueryInterrupted        = 1317
	MySQLCodeTruncatedWrongValueFor  = 1366
	MySQLCodeDataTooLong             = 1406
	MySQLCodeRowIsReferenced         = 1451
	MySQLCodeNoReferencedRow         = 1452
	MySQLCodeReadOnlyTransaction     = 1836
	MySQLCodeMaxExecutionTime        = 3024
	MySQLCodeCheckConstraintViolated = 3819
)

var mysqlErrCodeRegex = regexp.MustCompile(`Error (\d+)(?: \([0-9A-Z]{5}\))?:`)

// TranslateMySQLError maps standard database/sql, GORM, and MySQL driver errors
// to shared data sentinel errors while preserving the original error via %w.
// Unrecognized errors are returned unchanged.
func TranslateMySQLError(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, sql.ErrNoRows) || strings.EqualFold(strings.TrimSpace(err.Error()), "record not found") {
		if errors.Is(err, ErrRecordNotFound) {
			return err
		}
		return fmt.Errorf("%w: %w", ErrRecordNotFound, err)
	}

	if errors.Is(err, context.DeadlineExceeded) {
		if errors.Is(err, ErrQueryTimeout) {
			return err
		}
		return fmt.Errorf("%w: %w", ErrQueryTimeout, err)
	}

	if code, ok := extractMySQLErrorCode(err); ok {
		if sentinel := sentinelForMySQLCode(code); sentinel != nil {
			if errors.Is(err, sentinel) {
				return err
			}
			return fmt.Errorf("%w: %w", sentinel, err)
		}
	}

	// Fallback for GORM TranslateError mode (gorm.ErrDuplicatedKey / gorm.ErrForeignKeyViolated).
	lower := strings.ToLower(err.Error())
	switch {
	case strings.Contains(lower, "duplicated key not allowed") || strings.Contains(lower, "duplicate entry"):
		if errors.Is(err, ErrDuplicateEntry) {
			return err
		}
		return fmt.Errorf("%w: %w", ErrDuplicateEntry, err)
	case strings.Contains(lower, "violates foreign key constraint"):
		if errors.Is(err, ErrForeignKeyViolation) {
			return err
		}
		return fmt.Errorf("%w: %w", ErrForeignKeyViolation, err)
	case strings.Contains(lower, "violates check constraint"):
		if errors.Is(err, ErrCheckConstraintViolation) {
			return err
		}
		return fmt.Errorf("%w: %w", ErrCheckConstraintViolation, err)
	}

	return err
}

// IsRetryable reports whether err represents a transient MySQL concurrency error
// (deadlock or lock wait timeout) that is safe to retry inside a transaction.
func IsRetryable(err error) bool {
	if err == nil {
		return false
	}
	return errors.Is(err, ErrDeadlock) || errors.Is(err, ErrLockWaitTimeout)
}

func extractMySQLErrorCode(err error) (int, bool) {
	matches := mysqlErrCodeRegex.FindStringSubmatch(err.Error())
	if len(matches) < 2 {
		return 0, false
	}
	code, convErr := strconv.Atoi(matches[1])
	if convErr != nil {
		return 0, false
	}
	return code, true
}

func sentinelForMySQLCode(code int) error {
	switch code {
	case MySQLCodeDuplicateEntry:
		return ErrDuplicateEntry
	case MySQLCodeRowIsReferenced, MySQLCodeNoReferencedRow:
		return ErrForeignKeyViolation
	case MySQLCodeCheckConstraintViolated:
		return ErrCheckConstraintViolation
	case MySQLCodeBadNull:
		return ErrNullConstraintViolation
	case MySQLCodeDataTooLong:
		return ErrDataTooLong
	case MySQLCodeTruncatedWrongValue, MySQLCodeTruncatedWrongValueFor:
		return ErrInvalidValue
	case MySQLCodeDeadlock:
		return ErrDeadlock
	case MySQLCodeLockWaitTimeout:
		return ErrLockWaitTimeout
	case MySQLCodeTooManyConnections:
		return ErrTooManyConnections
	case MySQLCodeOptionPreventsStmt, MySQLCodeReadOnlyTransaction:
		return ErrReadOnly
	case MySQLCodeQueryInterrupted, MySQLCodeMaxExecutionTime:
		return ErrQueryTimeout
	default:
		return nil
	}
}
