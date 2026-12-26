package common_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/regiewby/digibank/identity-service/internal/common"
)

func TestServiceError(t *testing.T) {
	t.Run("known error code maps status and message", func(t *testing.T) {
		err := common.NewServiceError(common.ErrCode_BadRequest, []common.ErrorDetail{
			{ErrorCode: "BAD_FIELD", Message: "invalid", Path: "Field"},
		})
		if err.HTTPStatus != http.StatusBadRequest || err.Code != string(common.ErrCode_BadRequest) {
			t.Fatalf("unexpected service error: %+v", err)
		}
		if err.Error() != err.Message {
			t.Fatalf("expected Error() to return Message, got %q", err.Error())
		}
	})

	t.Run("unregistered error code falls back to ErrCode_Unregistered mapping", func(t *testing.T) {
		err := common.NewServiceError(common.ErrorCode("UNKNOWN_CODE"), nil)
		if err.HTTPStatus != http.StatusInternalServerError {
			t.Fatalf("expected 500 fallback, got %d", err.HTTPStatus)
		}
	})

	t.Run("Error returns Code when Message is empty", func(t *testing.T) {
		err := common.ServiceError{Code: "CUSTOM_CODE"}
		if err.Error() != "CUSTOM_CODE" {
			t.Fatalf("expected CUSTOM_CODE, got %q", err.Error())
		}
	})

	t.Run("AsServiceError extracts ServiceError and returns nil otherwise", func(t *testing.T) {
		svcErr := common.NewServiceError(common.ErrCode_Conflict, nil)
		if got := common.AsServiceError(svcErr); got != svcErr {
			t.Fatalf("expected extracted service error, got %v", got)
		}
		if got := common.AsServiceError(errors.New("plain error")); got != nil {
			t.Fatalf("expected nil for plain error, got %v", got)
		}
	})

	t.Run("ParseValidationErrors extracts validator.ValidationErrors", func(t *testing.T) {
		type sample struct {
			Email string `validate:"required,email"`
		}
		v := validator.New()
		err := v.Struct(sample{Email: "not-an-email"})
		details := common.ParseValidationErrors(err)
		if len(details) != 1 || details[0].ErrorCode != "VALIDATION_ERROR" {
			t.Fatalf("unexpected validation details: %+v", details)
		}

		if nonVal := common.ParseValidationErrors(errors.New("plain")); len(nonVal) != 0 {
			t.Fatalf("expected empty details for non-validation error, got %+v", nonVal)
		}
	})
}
