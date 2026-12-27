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
	"time"

	"github.com/gin-gonic/gin"
	"github.com/regiewby/digibank/application-service/handlers"
	"github.com/regiewby/digibank/application-service/internal/common"
	"github.com/regiewby/digibank/application-service/internal/entity"
	"github.com/regiewby/digibank/application-service/internal/model"
	"github.com/regiewby/digibank/common/slog"
)

const (
	testUserUUID = "24e78151-4b7a-41a7-af42-58e162dd0085"
	testAppUUID  = "9d84208e-7f7c-4f25-a4f1-61ab44d3e901"
)

type stubApplicationService struct {
	createResp *model.CreateApplicationResponse
	detailResp *model.ApplicationDetailResponse
	stepResp   *model.StepUpdateResponse
	kycResp    *model.CreateKYCCheckResponse
	submitResp *model.SubmitApplicationResponse
	err        error
}

func (s *stubApplicationService) Create(_ context.Context, _ *model.CreateApplicationRequest) (*model.CreateApplicationResponse, error) {
	return s.createResp, s.err
}
func (s *stubApplicationService) GetByID(_ context.Context, _ string) (*model.ApplicationDetailResponse, error) {
	return s.detailResp, s.err
}
func (s *stubApplicationService) GetCurrentByUserID(_ context.Context, _ string) (*model.ApplicationDetailResponse, error) {
	return s.detailResp, s.err
}
func (s *stubApplicationService) UpsertApplicant(_ context.Context, _ string, _ *model.UpsertApplicantRequest) (*model.StepUpdateResponse, error) {
	return s.stepResp, s.err
}
func (s *stubApplicationService) UpsertAddresses(_ context.Context, _ string, _ *model.UpsertAddressesRequest) (*model.StepUpdateResponse, error) {
	return s.stepResp, s.err
}
func (s *stubApplicationService) UpsertFinancialProfile(_ context.Context, _ string, _ *model.UpsertFinancialProfileRequest) (*model.StepUpdateResponse, error) {
	return s.stepResp, s.err
}
func (s *stubApplicationService) UpsertBeneficialOwners(_ context.Context, _ string, _ *model.UpsertBeneficialOwnersRequest) (*model.StepUpdateResponse, error) {
	return s.stepResp, s.err
}
func (s *stubApplicationService) CreateKYCCheck(_ context.Context, _ string, _ *model.CreateKYCCheckRequest) (*model.CreateKYCCheckResponse, error) {
	return s.kycResp, s.err
}
func (s *stubApplicationService) Submit(_ context.Context, _ string) (*model.SubmitApplicationResponse, error) {
	return s.submitResp, s.err
}

func setupTestRouter(svc *stubApplicationService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(func(c *gin.Context) {
		logger := slog.New(slog.Config{LogLevel: 2, LogFormat: "text", Output: io.Discard})
		c.Request = c.Request.WithContext(slog.NewContext(c.Request.Context(), logger))
		c.Next()
	})

	appSvc := handlers.NewApplicationService(nil, svc)
	routeCfg := &handlers.RouteConfig{
		AppEngine:          engine,
		ApplicationService: appSvc,
	}
	routeCfg.RegisterRoutes()
	return engine
}

func doRequest(router *gin.Engine, method, path, body, serviceID string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	if serviceID != "" {
		req.Header.Set("X-SERVICE-ID", serviceID)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestApplicationService_CreateApplication(t *testing.T) {
	validBody := `{"user_id":"24e78151-4b7a-41a7-af42-58e162dd0085","product_code":"SAVINGS_REGULAR","account_type":"INDIVIDUAL"}`

	t.Run("returns 201 on valid create request", func(t *testing.T) {
		router := setupTestRouter(&stubApplicationService{
			createResp: &model.CreateApplicationResponse{
				ApplicationID: testAppUUID,
				UserID:        testUserUUID,
				WorkflowID:    "application-onboarding-" + testAppUUID,
				RunID:         "run-1",
				Status:        entity.ApplicationStatusDraft,
				CurrentStep:   entity.StepStarted,
				NextStep:      "APPLICANT",
			},
		})
		rec := doRequest(router, http.MethodPost, "/api/v1/applications", validBody, "DIGIBANK")
		if rec.Code != http.StatusCreated {
			t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
		}
		var resp model.CreateApplicationResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil || resp.ApplicationID != testAppUUID {
			t.Fatalf("unexpected body: %s (err=%v)", rec.Body.String(), err)
		}
	})

	t.Run("returns 400 on malformed JSON", func(t *testing.T) {
		router := setupTestRouter(&stubApplicationService{})
		rec := doRequest(router, http.MethodPost, "/api/v1/applications", `{bad`, "DIGIBANK")
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", rec.Code)
		}
	})

	t.Run("returns 400 on missing required fields", func(t *testing.T) {
		router := setupTestRouter(&stubApplicationService{})
		rec := doRequest(router, http.MethodPost, "/api/v1/applications", `{}`, "DIGIBANK")
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", rec.Code)
		}
	})

	t.Run("returns 400 on invalid X-SERVICE-ID", func(t *testing.T) {
		router := setupTestRouter(&stubApplicationService{})
		rec := doRequest(router, http.MethodPost, "/api/v1/applications", validBody, "OTHER")
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", rec.Code)
		}
	})

	t.Run("maps 409 conflict and 500 errors", func(t *testing.T) {
		router409 := setupTestRouter(&stubApplicationService{err: common.NewServiceError(common.ErrCode_Conflict, nil)})
		if rec := doRequest(router409, http.MethodPost, "/api/v1/applications", validBody, "DIGIBANK"); rec.Code != http.StatusConflict {
			t.Fatalf("expected 409, got %d", rec.Code)
		}

		router500 := setupTestRouter(&stubApplicationService{err: common.NewServiceError(common.ErrCode_InternalServerError, nil)})
		if rec := doRequest(router500, http.MethodPost, "/api/v1/applications", validBody, "DIGIBANK"); rec.Code != http.StatusInternalServerError {
			t.Fatalf("expected 500, got %d", rec.Code)
		}

		routerUnexpected := setupTestRouter(&stubApplicationService{err: errors.New("boom")})
		if rec := doRequest(routerUnexpected, http.MethodPost, "/api/v1/applications", validBody, "DIGIBANK"); rec.Code != http.StatusInternalServerError {
			t.Fatalf("expected 500, got %d", rec.Code)
		}
	})
}

func TestApplicationService_ReadAndStepHandlers(t *testing.T) {
	now := time.Now().UTC()
	okStub := &stubApplicationService{
		detailResp: &model.ApplicationDetailResponse{
			ApplicationID: testAppUUID,
			UserID:        testUserUUID,
			Status:        entity.ApplicationStatusDraft,
			CurrentStep:   entity.StepStarted,
		},
		stepResp: &model.StepUpdateResponse{
			ApplicationID: testAppUUID,
			Status:        entity.ApplicationStatusDraft,
			CurrentStep:   entity.StepApplicantCompleted,
		},
		kycResp: &model.CreateKYCCheckResponse{
			KYCCheckID:    5,
			ApplicationID: testAppUUID,
			Status:        entity.ApplicationStatusDraft,
			CurrentStep:   entity.StepKYCCompleted,
		},
		submitResp: &model.SubmitApplicationResponse{
			ApplicationID: testAppUUID,
			WorkflowID:    "application-onboarding-" + testAppUUID,
			Status:        entity.ApplicationStatusSubmitted,
			CurrentStep:   entity.StepSubmitted,
			SubmittedAt:   now,
		},
	}

	router := setupTestRouter(okStub)

	cases := []struct {
		name     string
		method   string
		path     string
		body     string
		expected int
	}{
		{"get application ok", http.MethodGet, "/api/v1/applications/" + testAppUUID, "", http.StatusOK},
		{"get application invalid uuid", http.MethodGet, "/api/v1/applications/not-a-uuid", "", http.StatusBadRequest},
		{"get current application ok", http.MethodGet, "/api/v1/applications/current?user_id=" + testUserUUID, "", http.StatusOK},
		{"upsert applicant ok", http.MethodPut, "/api/v1/applications/" + testAppUUID + "/applicant", `{"nik":"123"}`, http.StatusOK},
		{"upsert applicant bad json", http.MethodPut, "/api/v1/applications/" + testAppUUID + "/applicant", `{bad`, http.StatusBadRequest},
		{"upsert applicant invalid uuid", http.MethodPut, "/api/v1/applications/not-a-uuid/applicant", `{}`, http.StatusBadRequest},
		{"upsert addresses ok", http.MethodPut, "/api/v1/applications/" + testAppUUID + "/addresses", `{"addresses":[]}`, http.StatusOK},
		{"upsert addresses bad json", http.MethodPut, "/api/v1/applications/" + testAppUUID + "/addresses", `{bad`, http.StatusBadRequest},
		{"upsert addresses invalid uuid", http.MethodPut, "/api/v1/applications/not-a-uuid/addresses", `{}`, http.StatusBadRequest},
		{"upsert financial ok", http.MethodPut, "/api/v1/applications/" + testAppUUID + "/financial-profile", `{"occupation":"Eng"}`, http.StatusOK},
		{"upsert financial bad json", http.MethodPut, "/api/v1/applications/" + testAppUUID + "/financial-profile", `{bad`, http.StatusBadRequest},
		{"upsert financial invalid uuid", http.MethodPut, "/api/v1/applications/not-a-uuid/financial-profile", `{}`, http.StatusBadRequest},
		{"upsert beneficial owners ok", http.MethodPut, "/api/v1/applications/" + testAppUUID + "/beneficial-owners", `{"beneficial_owners":[]}`, http.StatusOK},
		{"upsert beneficial owners bad json", http.MethodPut, "/api/v1/applications/" + testAppUUID + "/beneficial-owners", `{bad`, http.StatusBadRequest},
		{"upsert beneficial owners invalid uuid", http.MethodPut, "/api/v1/applications/not-a-uuid/beneficial-owners", `{}`, http.StatusBadRequest},
		{"create kyc check ok", http.MethodPost, "/api/v1/applications/" + testAppUUID + "/kyc-checks", `{}`, http.StatusCreated},
		{"create kyc check bad json", http.MethodPost, "/api/v1/applications/" + testAppUUID + "/kyc-checks", `{bad`, http.StatusBadRequest},
		{"create kyc check invalid uuid", http.MethodPost, "/api/v1/applications/not-a-uuid/kyc-checks", `{}`, http.StatusBadRequest},
		{"submit application ok", http.MethodPost, "/api/v1/applications/" + testAppUUID + "/submit", "", http.StatusOK},
		{"submit application invalid uuid", http.MethodPost, "/api/v1/applications/not-a-uuid/submit", "", http.StatusBadRequest},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := doRequest(router, tc.method, tc.path, tc.body, "DIGIBANK")
			if rec.Code != tc.expected {
				t.Fatalf("expected %d, got %d: %s", tc.expected, rec.Code, rec.Body.String())
			}
		})
	}

	t.Run("missing X-SERVICE-ID returns 400 across all endpoints", func(t *testing.T) {
		paths := []struct{ method, path string }{
			{http.MethodGet, "/api/v1/applications/" + testAppUUID},
			{http.MethodGet, "/api/v1/applications/current?user_id=" + testUserUUID},
			{http.MethodPut, "/api/v1/applications/" + testAppUUID + "/applicant"},
			{http.MethodPut, "/api/v1/applications/" + testAppUUID + "/addresses"},
			{http.MethodPut, "/api/v1/applications/" + testAppUUID + "/financial-profile"},
			{http.MethodPut, "/api/v1/applications/" + testAppUUID + "/beneficial-owners"},
			{http.MethodPost, "/api/v1/applications/" + testAppUUID + "/kyc-checks"},
			{http.MethodPost, "/api/v1/applications/" + testAppUUID + "/submit"},
		}
		for _, p := range paths {
			rec := doRequest(router, p.method, p.path, `{}`, "INVALID")
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("%s %s expected 400, got %d", p.method, p.path, rec.Code)
			}
		}
	})

	t.Run("service errors propagate cleanly across all endpoints", func(t *testing.T) {
		errRouter := setupTestRouter(&stubApplicationService{
			err: common.NewServiceError(common.ErrCode_ResourceNotFound, nil),
		})
		paths := []struct{ method, path string }{
			{http.MethodGet, "/api/v1/applications/" + testAppUUID},
			{http.MethodGet, "/api/v1/applications/current?user_id=" + testUserUUID},
			{http.MethodPut, "/api/v1/applications/" + testAppUUID + "/applicant"},
			{http.MethodPut, "/api/v1/applications/" + testAppUUID + "/addresses"},
			{http.MethodPut, "/api/v1/applications/" + testAppUUID + "/financial-profile"},
			{http.MethodPut, "/api/v1/applications/" + testAppUUID + "/beneficial-owners"},
			{http.MethodPost, "/api/v1/applications/" + testAppUUID + "/kyc-checks"},
			{http.MethodPost, "/api/v1/applications/" + testAppUUID + "/submit"},
		}
		for _, p := range paths {
			rec := doRequest(errRouter, p.method, p.path, `{}`, "DIGIBANK")
			if rec.Code != http.StatusNotFound {
				t.Fatalf("%s %s expected 404, got %d", p.method, p.path, rec.Code)
			}
		}
	})
}
