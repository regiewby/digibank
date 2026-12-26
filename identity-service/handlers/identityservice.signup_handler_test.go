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
	createResp     *model.GenericResponse
	createErr      error
	requestOTPResp *model.RequestOTPResponse
	requestOTPErr  error
	verifyOTPResp  *model.AuthSessionResponse
	verifyOTPErr   error
	createPINResp  *model.GenericResponse
	createPINErr   error
	loginMFAResp   *model.AuthSessionResponse
	loginMFAErr    error
	bindDeviceResp *model.BindDeviceResponse
	bindDeviceErr  error
	lastSessionID  string
}

func (s *stubAuthService) Create(_ context.Context, _ *model.SignupRequest) (*model.GenericResponse, error) {
	return s.createResp, s.createErr
}

func (s *stubAuthService) RequestOTP(_ context.Context, _ *model.RequestOTPRequest) (*model.RequestOTPResponse, error) {
	return s.requestOTPResp, s.requestOTPErr
}

func (s *stubAuthService) VerifyOTP(_ context.Context, _ *model.VerifyOTPRequest) (*model.AuthSessionResponse, error) {
	return s.verifyOTPResp, s.verifyOTPErr
}

func (s *stubAuthService) CreatePIN(_ context.Context, req *model.CreatePINRequest) (*model.GenericResponse, error) {
	s.lastSessionID = req.SessionID
	return s.createPINResp, s.createPINErr
}

func (s *stubAuthService) LoginMFA(_ context.Context, req *model.LoginMFARequest) (*model.AuthSessionResponse, error) {
	s.lastSessionID = req.SessionID
	return s.loginMFAResp, s.loginMFAErr
}

func (s *stubAuthService) BindDevice(_ context.Context, req *model.BindDeviceRequest) (*model.BindDeviceResponse, error) {
	s.lastSessionID = req.SessionID
	return s.bindDeviceResp, s.bindDeviceErr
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

func doJSONPost(router *gin.Engine, path, body string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestIdentityService_Signup(t *testing.T) {
	defaultHeaders := map[string]string{"X-SERVICE-ID": "DIGIBANK"}

	t.Run("returns 201 with generic success response", func(t *testing.T) {
		router := setupTestRouter(&stubAuthService{createResp: &model.GenericResponse{Success: true}})
		rec := doJSONPost(router, "/api/identity/v1/signup", `{"type":"PHONENUMBER","identifier":"+62881115556666"}`, defaultHeaders)
		if rec.Code != http.StatusCreated {
			t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
		}
		var resp model.GenericResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil || !resp.Success {
			t.Fatalf("expected success=true, got %s (err=%v)", rec.Body.String(), err)
		}
	})

	t.Run("returns 400 on malformed JSON, missing fields, invalid type, or invalid header", func(t *testing.T) {
		router := setupTestRouter(&stubAuthService{})
		cases := []struct {
			body    string
			headers map[string]string
		}{
			{`{invalid-json`, defaultHeaders},
			{`{}`, defaultHeaders},
			{`{"type":"USERNAME","identifier":"alice"}`, defaultHeaders},
			{`{"type":"PHONENUMBER","identifier":"+62881115556666"}`, map[string]string{"X-SERVICE-ID": "OTHER"}},
		}
		for _, tc := range cases {
			if rec := doJSONPost(router, "/api/identity/v1/signup", tc.body, tc.headers); rec.Code != http.StatusBadRequest {
				t.Fatalf("expected 400 for body=%s, got %d", tc.body, rec.Code)
			}
		}
	})

	t.Run("maps ServiceError and unexpected errors", func(t *testing.T) {
		for _, tc := range []struct {
			err  error
			code int
		}{
			{common.NewServiceError(common.ErrCode_Conflict, nil), http.StatusConflict},
			{common.NewServiceError(common.ErrCode_InternalServerError, nil), http.StatusInternalServerError},
			{errors.New("unexpected"), http.StatusInternalServerError},
		} {
			router := setupTestRouter(&stubAuthService{createErr: tc.err})
			rec := doJSONPost(router, "/api/identity/v1/signup", `{"type":"EMAIL","identifier":"user@digibank.io"}`, defaultHeaders)
			if rec.Code != tc.code {
				t.Fatalf("expected %d, got %d", tc.code, rec.Code)
			}
		}
	})
}

func TestIdentityService_OTPHandlers(t *testing.T) {
	defaultHeaders := map[string]string{"X-SERVICE-ID": "DIGIBANK"}

	t.Run("POST /api/identity/v1/otp succeeds and handles errors", func(t *testing.T) {
		router := setupTestRouter(&stubAuthService{
			requestOTPResp: &model.RequestOTPResponse{ChallengeID: "ch-1", ExpiresIn: 300},
		})
		rec := doJSONPost(router, "/api/identity/v1/otp", `{"type":"PHONENUMBER","identifier":"+62881115556666","purpose":"LOGIN"}`, defaultHeaders)
		if rec.Code != http.StatusCreated {
			t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
		}

		// Bad header, bad JSON, missing fields, invalid type
		if rec := doJSONPost(router, "/api/identity/v1/otp", `{}`, nil); rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 on missing header, got %d", rec.Code)
		}
		if rec := doJSONPost(router, "/api/identity/v1/otp", `{bad`, defaultHeaders); rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 on bad json, got %d", rec.Code)
		}
		if rec := doJSONPost(router, "/api/identity/v1/otp", `{}`, defaultHeaders); rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 on missing fields, got %d", rec.Code)
		}
		if rec := doJSONPost(router, "/api/identity/v1/otp", `{"type":"INVALID","identifier":"x"}`, defaultHeaders); rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 on invalid type, got %d", rec.Code)
		}

		errRouter := setupTestRouter(&stubAuthService{requestOTPErr: common.NewServiceError(common.ErrCode_ResourceNotFound, nil)})
		if rec := doJSONPost(errRouter, "/api/identity/v1/otp", `{"type":"EMAIL","identifier":"a@b.com"}`, defaultHeaders); rec.Code != http.StatusNotFound {
			t.Fatalf("expected 404, got %d", rec.Code)
		}
		err500Router := setupTestRouter(&stubAuthService{requestOTPErr: common.NewServiceError(common.ErrCode_InternalServerError, nil)})
		if rec := doJSONPost(err500Router, "/api/identity/v1/otp", `{"type":"EMAIL","identifier":"a@b.com"}`, defaultHeaders); rec.Code != http.StatusInternalServerError {
			t.Fatalf("expected 500, got %d", rec.Code)
		}
		errPlainRouter := setupTestRouter(&stubAuthService{requestOTPErr: errors.New("plain error")})
		if rec := doJSONPost(errPlainRouter, "/api/identity/v1/otp", `{"type":"EMAIL","identifier":"a@b.com"}`, defaultHeaders); rec.Code != http.StatusInternalServerError {
			t.Fatalf("expected 500 on plain error, got %d", rec.Code)
		}
	})

	t.Run("POST /api/identity/v1/otp/verify succeeds and handles errors", func(t *testing.T) {
		router := setupTestRouter(&stubAuthService{
			verifyOTPResp: &model.AuthSessionResponse{SessionID: "sess-1", AccessToken: "tok", RefreshToken: "ref", TokenType: "Bearer", ExpiresIn: 900},
		})
		rec := doJSONPost(router, "/api/identity/v1/otp/verify", `{"challenge_id":"ch-1","code":"123456"}`, defaultHeaders)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
		}

		if rec := doJSONPost(router, "/api/identity/v1/otp/verify", `{}`, nil); rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 on missing header")
		}
		if rec := doJSONPost(router, "/api/identity/v1/otp/verify", `{bad`, defaultHeaders); rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 on bad json")
		}
		if rec := doJSONPost(router, "/api/identity/v1/otp/verify", `{"challenge_id":"ch-1","code":"12"}`, defaultHeaders); rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 on short code")
		}

		errRouter := setupTestRouter(&stubAuthService{verifyOTPErr: common.NewServiceError(common.ErrCode_Unauthorized, nil)})
		if rec := doJSONPost(errRouter, "/api/identity/v1/otp/verify", `{"challenge_id":"ch-1","code":"123456"}`, defaultHeaders); rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d", rec.Code)
		}
	})
}

func TestIdentityService_PINAndLoginMFAHandlers(t *testing.T) {
	defaultHeaders := map[string]string{"X-SERVICE-ID": "DIGIBANK"}

	t.Run("POST /api/identity/v1/pin resolves session from header and handles errors", func(t *testing.T) {
		svc := &stubAuthService{createPINResp: &model.GenericResponse{Success: true}}
		router := setupTestRouter(svc)

		rec := doJSONPost(router, "/api/identity/v1/pin", `{"pin":"123456"}`, map[string]string{
			"X-SERVICE-ID": "DIGIBANK",
			"X-SESSION-ID": "sess-from-header",
		})
		if rec.Code != http.StatusCreated || svc.lastSessionID != "sess-from-header" {
			t.Fatalf("expected 201 with session from header, got code=%d sid=%q", rec.Code, svc.lastSessionID)
		}

		if rec := doJSONPost(router, "/api/identity/v1/pin", `{"pin":"123456"}`, nil); rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 on missing header")
		}
		if rec := doJSONPost(router, "/api/identity/v1/pin", `{bad`, defaultHeaders); rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 on bad json")
		}
		if rec := doJSONPost(router, "/api/identity/v1/pin", `{"pin":"12"}`, defaultHeaders); rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 on invalid pin")
		}

		errRouter := setupTestRouter(&stubAuthService{createPINErr: common.NewServiceError(common.ErrCode_Conflict, nil)})
		if rec := doJSONPost(errRouter, "/api/identity/v1/pin", `{"session_id":"s1","pin":"123456"}`, defaultHeaders); rec.Code != http.StatusConflict {
			t.Fatalf("expected 409, got %d", rec.Code)
		}
	})

	t.Run("POST /api/identity/v1/login-mfa succeeds and handles errors", func(t *testing.T) {
		svc := &stubAuthService{
			loginMFAResp: &model.AuthSessionResponse{SessionID: "sess-body", AccessToken: "tok", RefreshToken: "ref", TokenType: "Bearer", ExpiresIn: 900, HasPIN: true},
		}
		router := setupTestRouter(svc)

		rec := doJSONPost(router, "/api/identity/v1/login-mfa", `{"session_id":"sess-body","pin":"123456"}`, defaultHeaders)
		if rec.Code != http.StatusOK || svc.lastSessionID != "sess-body" {
			t.Fatalf("expected 200 with session from body, got code=%d sid=%q", rec.Code, svc.lastSessionID)
		}

		// Invalid Bearer token leaves session empty (delegated to service -> 401)
		errSvc := &stubAuthService{loginMFAErr: common.NewServiceError(common.ErrCode_Unauthorized, nil)}
		errRouter := setupTestRouter(errSvc)
		rec = doJSONPost(errRouter, "/api/identity/v1/login-mfa", `{"pin":"123456"}`, map[string]string{
			"X-SERVICE-ID":  "DIGIBANK",
			"Authorization": "Bearer invalid.jwt.token",
		})
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d", rec.Code)
		}

		if rec := doJSONPost(router, "/api/identity/v1/login-mfa", `{"pin":"123456"}`, nil); rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 on missing header")
		}
		if rec := doJSONPost(router, "/api/identity/v1/login-mfa", `{bad`, defaultHeaders); rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 on bad json")
		}
		if rec := doJSONPost(router, "/api/identity/v1/login-mfa", `{"pin":"abc"}`, defaultHeaders); rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 on invalid pin")
		}
	})

	t.Run("POST /api/identity/v1/device binds device and handles errors", func(t *testing.T) {
		svc := &stubAuthService{
			bindDeviceResp: &model.BindDeviceResponse{DeviceID: "dev-1", DeviceName: "iPhone 16", DeviceType: "IOS", IsTrusted: true},
		}
		router := setupTestRouter(svc)

		rec := doJSONPost(router, "/api/identity/v1/device", `{"device_id":"dev-1","device_name":"iPhone 16","device_type":"IOS"}`, map[string]string{
			"X-SERVICE-ID": "DIGIBANK",
			"X-SESSION-ID": "sess-dev",
		})
		if rec.Code != http.StatusCreated || svc.lastSessionID != "sess-dev" {
			t.Fatalf("expected 201 with session from header, got code=%d sid=%q", rec.Code, svc.lastSessionID)
		}

		if rec := doJSONPost(router, "/api/identity/v1/device", `{}`, nil); rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 on missing header")
		}
		if rec := doJSONPost(router, "/api/identity/v1/device", `{bad`, defaultHeaders); rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 on bad json")
		}
		if rec := doJSONPost(router, "/api/identity/v1/device", `{}`, defaultHeaders); rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 on missing fields")
		}
		if rec := doJSONPost(router, "/api/identity/v1/device", `{"device_id":"dev-1","device_type":"DESKTOP"}`, defaultHeaders); rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 on invalid device_type")
		}

		errRouter := setupTestRouter(&stubAuthService{bindDeviceErr: common.NewServiceError(common.ErrCode_Forbidden, nil)})
		if rec := doJSONPost(errRouter, "/api/identity/v1/device", `{"device_id":"dev-1","device_type":"IOS"}`, defaultHeaders); rec.Code != http.StatusForbidden {
			t.Fatalf("expected 403, got %d", rec.Code)
		}
	})
}
