package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/regiewby/digibank/common/slog"
	"github.com/regiewby/digibank/identity-service/handlers"
	"github.com/regiewby/digibank/identity-service/internal/common"
	"github.com/regiewby/digibank/identity-service/internal/model"
)

type stubAuthService struct {
	resp *model.GenericResponse
	err  error
}

func (s *stubAuthService) Create(_ context.Context, _ *model.SignupRequest) (*model.GenericResponse, error) {
	return s.resp, s.err
}

func setupTestRouter(svc *stubAuthService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(func(c *gin.Context) {
		logger := slog.New(slog.Config{LogLevel: 2, LogFormat: "text", Output: io.Discard})
		c.Request = c.Request.WithContext(slog.NewContext(c.Request.Context(), logger))
		c.Next()
	})

	identitySvc := handlers.NewIdentityService(nil, svc)
	routeCfg := &handlers.RouteConfig{
		AppEngine:       engine,
		IdentityService: identitySvc,
	}
	routeCfg.RegisterRoutes()
	return engine
}

func TestIdentityService_Signup(t *testing.T) {
	t.Run("returns 201 with generic success response", func(t *testing.T) {
		router := setupTestRouter(&stubAuthService{
			resp: &model.GenericResponse{Success: true},
		})

		req := httptest.NewRequest(http.MethodPost, "/api/identity/v1/signup", bytes.NewBufferString(`{"type":"PHONENUMBER","identifier":"+62881115556666"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-SERVICE-ID", "DIGIBANK")
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
		}
		var resp model.GenericResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil || !resp.Success {
			t.Fatalf("expected success=true, got %s (err=%v)", rec.Body.String(), err)
		}
	})

	t.Run("returns 400 on malformed JSON body", func(t *testing.T) {
		router := setupTestRouter(&stubAuthService{})

		req := httptest.NewRequest(http.MethodPost, "/api/identity/v1/signup", bytes.NewBufferString(`{invalid-json`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-SERVICE-ID", "DIGIBANK")
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d: %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("returns 400 on missing required fields", func(t *testing.T) {
		router := setupTestRouter(&stubAuthService{})

		req := httptest.NewRequest(http.MethodPost, "/api/identity/v1/signup", bytes.NewBufferString(`{}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-SERVICE-ID", "DIGIBANK")
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d: %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("returns 400 on invalid identifier type", func(t *testing.T) {
		router := setupTestRouter(&stubAuthService{})

		req := httptest.NewRequest(http.MethodPost, "/api/identity/v1/signup", bytes.NewBufferString(`{"type":"USERNAME","identifier":"alice"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-SERVICE-ID", "DIGIBANK")
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d: %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("returns 400 on invalid X-SERVICE-ID header", func(t *testing.T) {
		router := setupTestRouter(&stubAuthService{})

		req := httptest.NewRequest(http.MethodPost, "/api/identity/v1/signup", bytes.NewBufferString(`{"type":"PHONENUMBER","identifier":"+62881115556666"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-SERVICE-ID", "OTHER")
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d: %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("maps ServiceError 409 conflict from service", func(t *testing.T) {
		router := setupTestRouter(&stubAuthService{
			err: common.NewServiceError(common.ErrCode_Conflict, nil),
		})

		req := httptest.NewRequest(http.MethodPost, "/api/identity/v1/signup", bytes.NewBufferString(`{"type":"EMAIL","identifier":"user@digibank.io"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-SERVICE-ID", "DIGIBANK")
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusConflict {
			t.Fatalf("expected 409, got %d: %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("maps ServiceError 500 internal error from service", func(t *testing.T) {
		router := setupTestRouter(&stubAuthService{
			err: common.NewServiceError(common.ErrCode_InternalServerError, nil),
		})

		req := httptest.NewRequest(http.MethodPost, "/api/identity/v1/signup", bytes.NewBufferString(`{"type":"EMAIL","identifier":"user@digibank.io"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-SERVICE-ID", "DIGIBANK")
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("expected 500, got %d: %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("maps unexpected non-ServiceError to 500", func(t *testing.T) {
		router := setupTestRouter(&stubAuthService{
			err: errors.New("unexpected panic-like error"),
		})

		req := httptest.NewRequest(http.MethodPost, "/api/identity/v1/signup", bytes.NewBufferString(`{"type":"EMAIL","identifier":"user@digibank.io"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-SERVICE-ID", "DIGIBANK")
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("expected 500, got %d: %s", rec.Code, rec.Body.String())
		}
	})
}
