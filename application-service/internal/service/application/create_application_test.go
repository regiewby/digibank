package application_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/regiewby/digibank/application-service/internal/common"
	"github.com/regiewby/digibank/application-service/internal/entity"
	"github.com/regiewby/digibank/application-service/internal/model"
	"github.com/regiewby/digibank/application-service/internal/service/application"
	"github.com/regiewby/digibank/application-service/internal/temporal"
	"github.com/regiewby/digibank/application-service/internal/temporal/workflow"
	"github.com/regiewby/digibank/common/data"
	"github.com/regiewby/digibank/common/slog"
)

const (
	testUserUUID     = "24e78151-4b7a-41a7-af42-58e162dd0085"
	testDraftAppUUID = "9d84208e-7f7c-4f25-a4f1-61ab44d3e901"
	testSubAppUUID   = "9d84208e-7f7c-4f25-a4f1-61ab44d3e902"
	testMissingUUID  = "9d84208e-7f7c-4f25-a4f1-61ab44d3e999"
)

type stubApplicationRepo struct {
	nextID     int64
	nextKYCID  int64
	apps       map[string]*entity.Application
	applicants map[string]*entity.Applicant
	addresses  map[string][]*entity.Address
	financials map[string]*entity.FinancialProfile
	owners     map[string][]*entity.BeneficialOwner
	kycChecks  map[string][]*entity.KYCCheck
	findErr    error
	createErr  error
	upsertErr  error
	updateErr  error
	deleteErr  error
	deletedIDs []string
}

func newStubApplicationRepo() *stubApplicationRepo {
	return &stubApplicationRepo{
		nextID:     1,
		nextKYCID:  1,
		apps:       make(map[string]*entity.Application),
		applicants: make(map[string]*entity.Applicant),
		addresses:  make(map[string][]*entity.Address),
		financials: make(map[string]*entity.FinancialProfile),
		owners:     make(map[string][]*entity.BeneficialOwner),
		kycChecks:  make(map[string][]*entity.KYCCheck),
	}
}

func (r *stubApplicationRepo) Create(_ context.Context, app *entity.Application) error {
	if r.createErr != nil {
		return r.createErr
	}
	app.ID = r.nextID
	r.nextID++
	copied := *app
	r.apps[app.ApplicationID] = &copied
	return nil
}

func (r *stubApplicationRepo) FindByApplicationID(_ context.Context, applicationID string) (*entity.Application, error) {
	if r.findErr != nil {
		return nil, r.findErr
	}
	app, ok := r.apps[applicationID]
	if !ok {
		return nil, data.ErrRecordNotFound
	}
	return app, nil
}

func (r *stubApplicationRepo) FindFullByApplicationID(ctx context.Context, applicationID string) (*entity.ApplicationAggregate, error) {
	app, err := r.FindByApplicationID(ctx, applicationID)
	if err != nil {
		return nil, err
	}
	return &entity.ApplicationAggregate{
		Application:      app,
		Applicant:        r.applicants[applicationID],
		Addresses:        r.addresses[applicationID],
		FinancialProfile: r.financials[applicationID],
		BeneficialOwners: r.owners[applicationID],
		KYCChecks:        r.kycChecks[applicationID],
	}, nil
}

func (r *stubApplicationRepo) FindActiveByUserID(_ context.Context, userID string) (*entity.ApplicationAggregate, error) {
	if r.findErr != nil {
		return nil, r.findErr
	}
	for id, app := range r.apps {
		if app.UserID == userID && (app.Status == entity.ApplicationStatusDraft || app.Status == entity.ApplicationStatusSubmitted) {
			return &entity.ApplicationAggregate{
				Application:      app,
				Applicant:        r.applicants[id],
				Addresses:        r.addresses[id],
				FinancialProfile: r.financials[id],
				BeneficialOwners: r.owners[id],
				KYCChecks:        r.kycChecks[id],
			}, nil
		}
	}
	return nil, data.ErrRecordNotFound
}

func (r *stubApplicationRepo) FindActiveByUserAndProduct(_ context.Context, userID string, productCode string) (*entity.Application, error) {
	if r.findErr != nil {
		return nil, r.findErr
	}
	for _, app := range r.apps {
		if app.UserID == userID && app.ProductCode == productCode &&
			(app.Status == entity.ApplicationStatusDraft || app.Status == entity.ApplicationStatusSubmitted) {
			return app, nil
		}
	}
	return nil, data.ErrRecordNotFound
}

func (r *stubApplicationRepo) UpsertApplicant(_ context.Context, applicant *entity.Applicant) error {
	if r.upsertErr != nil {
		return r.upsertErr
	}
	r.applicants[applicant.ApplicationID] = applicant
	return nil
}

func (r *stubApplicationRepo) ReplaceAddresses(_ context.Context, applicationID string, addresses []*entity.Address) error {
	if r.upsertErr != nil {
		return r.upsertErr
	}
	r.addresses[applicationID] = addresses
	return nil
}

func (r *stubApplicationRepo) UpsertFinancialProfile(_ context.Context, profile *entity.FinancialProfile) error {
	if r.upsertErr != nil {
		return r.upsertErr
	}
	r.financials[profile.ApplicationID] = profile
	if !profile.BeneficialOwnerFlag {
		delete(r.owners, profile.ApplicationID)
	}
	return nil
}

func (r *stubApplicationRepo) ReplaceBeneficialOwners(_ context.Context, applicationID string, owners []*entity.BeneficialOwner) error {
	if r.upsertErr != nil {
		return r.upsertErr
	}
	r.owners[applicationID] = owners
	return nil
}

func (r *stubApplicationRepo) CreateKYCCheck(_ context.Context, check *entity.KYCCheck) error {
	if r.upsertErr != nil {
		return r.upsertErr
	}
	check.ID = r.nextKYCID
	r.nextKYCID++
	r.kycChecks[check.ApplicationID] = append(r.kycChecks[check.ApplicationID], check)
	return nil
}

func (r *stubApplicationRepo) UpdateStatus(_ context.Context, applicationID string, status entity.ApplicationStatus, submittedAt *time.Time) error {
	if r.updateErr != nil {
		return r.updateErr
	}
	app, ok := r.apps[applicationID]
	if !ok {
		return data.ErrRecordNotFound
	}
	app.Status = status
	if submittedAt != nil {
		app.SubmittedAt = submittedAt
	}
	return nil
}

func (r *stubApplicationRepo) FindExpiredDraftIDs(_ context.Context, _ time.Time) ([]string, error) {
	return nil, nil
}
func (r *stubApplicationRepo) ExpireDraftApplications(_ context.Context, _ time.Time) (int64, error) {
	return 0, nil
}

func (r *stubApplicationRepo) Delete(_ context.Context, applicationID string) error {
	if r.deleteErr != nil {
		return r.deleteErr
	}
	r.deletedIDs = append(r.deletedIDs, applicationID)
	delete(r.apps, applicationID)
	return nil
}

type stubWorkflowClient struct {
	startErr  error
	stepErr   error
	submitErr error
	lastInput workflow.ApplicationWorkflowInput
	lastStep  entity.OnboardingStep
	submitted bool
}

func (c *stubWorkflowClient) StartApplicationWorkflow(_ context.Context, input workflow.ApplicationWorkflowInput) (*temporal.WorkflowExecution, error) {
	c.lastInput = input
	if c.startErr != nil {
		return nil, c.startErr
	}
	return &temporal.WorkflowExecution{
		WorkflowID: temporal.ApplicationWorkflowID(input.ApplicationID),
		RunID:      "run-001",
	}, nil
}

func (c *stubWorkflowClient) SignalStepUpdated(_ context.Context, _ string, step entity.OnboardingStep) error {
	c.lastStep = step
	return c.stepErr
}

func (c *stubWorkflowClient) SignalSubmitApplication(_ context.Context, _ string) error {
	if c.submitErr != nil {
		return c.submitErr
	}
	c.submitted = true
	return nil
}

func (c *stubWorkflowClient) SignalExpireApplication(_ context.Context, _ string) error { return nil }
func (c *stubWorkflowClient) QueryApplicationState(_ context.Context, _ string) (*workflow.ApplicationWorkflowState, error) {
	return nil, nil
}
func (c *stubWorkflowClient) EnsureExpireDraftCronWorkflow(_ context.Context, _ string, _ time.Duration) error {
	return nil
}

func newTestContext() context.Context {
	logger := slog.New(slog.Config{LogLevel: 2, LogFormat: "text", Output: io.Discard})
	return slog.NewContext(context.Background(), logger)
}

func strPtr(s string) *string { return &s }

func TestApplicationService_CreateAndFullOnboardingFlow(t *testing.T) {
	ctx := newTestContext()
	repo := newStubApplicationRepo()
	wfClient := &stubWorkflowClient{}
	svc := application.NewApplicationService(repo, wfClient, validator.New(), 48*time.Hour)

	// Step 4: Create DRAFT
	createResp, err := svc.Create(ctx, &model.CreateApplicationRequest{
		UserID:           testUserUUID,
		ProductCode:      "savings_regular",
		AccountType:      "individual",
		PurposeOfOpening: strPtr("  Personal Savings  "),
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	appID := createResp.ApplicationID
	if appID == "" || createResp.Status != entity.ApplicationStatusDraft || createResp.NextStep != application.NextStepApplicant {
		t.Fatalf("unexpected createResp: %+v", createResp)
	}
	if wfClient.lastInput.DraftTimeout != 48*time.Hour || wfClient.lastInput.ApplicationID != appID {
		t.Fatalf("unexpected workflow input: %+v", wfClient.lastInput)
	}

	// Resume check right after Step 4
	detail, err := svc.GetCurrentByUserID(ctx, testUserUUID)
	if err != nil || detail.ApplicationID != appID || detail.CurrentStep != entity.StepStarted || detail.NextStep != application.NextStepApplicant {
		t.Fatalf("unexpected detail after step 4: %+v (err=%v)", detail, err)
	}

	// Step 5: Upsert Applicant
	stepResp, err := svc.UpsertApplicant(ctx, appID, &model.UpsertApplicantRequest{
		NIK:              "3171234567890001",
		FullName:         "Budi Santoso",
		PlaceOfBirth:     "Jakarta",
		DateOfBirth:      "1995-05-17",
		Gender:           "male",
		MaritalStatus:    "single",
		Nationality:      entity.Nationality("wni"),
		MotherMaidenName: "Siti Aminah",
		PhoneNumber:      "+6281234567890",
		Email:            "Budi@Example.com",
		NPWP:             strPtr("  "),
	})
	if err != nil || stepResp.CurrentStep != entity.StepApplicantCompleted || stepResp.NextStep != application.NextStepAddresses {
		t.Fatalf("UpsertApplicant unexpected: %+v (err=%v)", stepResp, err)
	}

	detail, _ = svc.GetByID(ctx, appID)
	if detail.CurrentStep != entity.StepApplicantCompleted || detail.Applicant == nil {
		t.Fatalf("expected applicant completed progress, got %+v", detail)
	}

	// Step 6: Upsert Addresses
	stepResp, err = svc.UpsertAddresses(ctx, appID, &model.UpsertAddressesRequest{
		Addresses: []model.AddressInput{
			{
				AddressType:     entity.AddressType("ktp"),
				StreetAddress:   "Jl. Sudirman No. 10",
				RT:              strPtr("001"),
				RW:              strPtr("002"),
				ProvinceCode:    "31",
				CityCode:        "3171",
				DistrictCode:    "317101",
				SubdistrictCode: "3171011001",
				PostalCode:      "10220",
			},
		},
	})
	if err != nil || stepResp.CurrentStep != entity.StepAddressCompleted || stepResp.NextStep != application.NextStepFinancialProfile {
		t.Fatalf("UpsertAddresses unexpected: %+v (err=%v)", stepResp, err)
	}

	detail, _ = svc.GetByID(ctx, appID)
	if detail.CurrentStep != entity.StepAddressCompleted || len(detail.Addresses) != 1 {
		t.Fatalf("expected address completed progress, got %+v", detail)
	}

	// Step 7: Upsert Financial Profile (BO = true)
	stepResp, err = svc.UpsertFinancialProfile(ctx, appID, &model.UpsertFinancialProfileRequest{
		Occupation:                  "Software Engineer",
		EmploymentStatus:            "full_time",
		CompanyName:                 strPtr("PT Digibank"),
		BusinessType:                strPtr("TECH"),
		SourceOfFunds:               "SALARY",
		MonthlyIncomeRange:          "10M_25M",
		EstimatedMonthlyTransaction: "5M_10M",
		BeneficialOwnerFlag:         true,
	})
	if err != nil || stepResp.CurrentStep != entity.StepFinancialCompleted || stepResp.NextStep != application.NextStepBeneficialOwners {
		t.Fatalf("UpsertFinancialProfile unexpected: %+v (err=%v)", stepResp, err)
	}

	detail, _ = svc.GetByID(ctx, appID)
	if detail.NextStep != application.NextStepBeneficialOwners {
		t.Fatalf("expected next step BENEFICIAL_OWNERS, got %s", detail.NextStep)
	}

	// Step 8: Upsert Beneficial Owners
	stepResp, err = svc.UpsertBeneficialOwners(ctx, appID, &model.UpsertBeneficialOwnersRequest{
		BeneficialOwners: []model.BeneficialOwnerInput{
			{
				FullName:      "Andi Santoso",
				NIK:           "3171234567890099",
				DateOfBirth:   "1965-03-12",
				Relationship:  "FATHER",
				SourceOfFunds: "BUSINESS",
			},
		},
	})
	if err != nil || stepResp.CurrentStep != entity.StepBeneficialOwnerCompleted || stepResp.NextStep != application.NextStepKYCChecks {
		t.Fatalf("UpsertBeneficialOwners unexpected: %+v (err=%v)", stepResp, err)
	}

	detail, _ = svc.GetByID(ctx, appID)
	if detail.CurrentStep != entity.StepBeneficialOwnerCompleted || len(detail.BeneficialOwners) != 1 {
		t.Fatalf("expected beneficial owner completed progress, got %+v", detail)
	}

	// Step 9: Create KYC Check
	now := time.Now().UTC()
	risk := entity.RiskRating("low")
	kycResp, err := svc.CreateKYCCheck(ctx, appID, &model.CreateKYCCheckRequest{
		LivenessStatus:       strPtr("PASSED"),
		FaceMatchStatus:      strPtr("PASSED"),
		RiskRating:           &risk,
		ConsentAcceptedAt:    &now,
		PrivacyPolicyVersion: "v1.0",
	})
	if err != nil || kycResp.KYCCheckID != 1 || kycResp.NextStep != application.NextStepSubmit {
		t.Fatalf("CreateKYCCheck unexpected: %+v (err=%v)", kycResp, err)
	}

	detail, _ = svc.GetByID(ctx, appID)
	if detail.CurrentStep != entity.StepKYCCompleted || len(detail.KYCChecks) != 1 {
		t.Fatalf("expected KYC completed progress, got %+v", detail)
	}

	// Step 10: Submit
	submitResp, err := svc.Submit(ctx, appID)
	if err != nil || submitResp.Status != entity.ApplicationStatusSubmitted || !wfClient.submitted {
		t.Fatalf("Submit unexpected: %+v (err=%v, submitted=%v)", submitResp, err, wfClient.submitted)
	}

	detail, _ = svc.GetByID(ctx, appID)
	if detail.CurrentStep != entity.StepSubmitted || detail.NextStep != application.NextStepNone {
		t.Fatalf("expected submitted state, got %+v", detail)
	}
}

func TestApplicationService_EdgeCasesAndErrors(t *testing.T) {
	ctx := newTestContext()

	t.Run("Create validation, conflict, db error, and workflow compensation", func(t *testing.T) {
		svcNilVal := application.NewApplicationService(newStubApplicationRepo(), &stubWorkflowClient{}, nil, 0)
		if _, err := svcNilVal.Create(ctx, nil); common.AsServiceError(err).HTTPStatus != http.StatusBadRequest {
			t.Fatal("expected 400 on nil req")
		}
		if _, err := svcNilVal.Create(ctx, &model.CreateApplicationRequest{}); common.AsServiceError(err).HTTPStatus != http.StatusBadRequest {
			t.Fatal("expected 400 on invalid req")
		}

		req := &model.CreateApplicationRequest{
			UserID:      testUserUUID,
			ProductCode: "SAVINGS_REGULAR",
			AccountType: "INDIVIDUAL",
		}

		repo := newStubApplicationRepo()
		repo.findErr = errors.New("db down")
		svc := application.NewApplicationService(repo, &stubWorkflowClient{}, validator.New(), 0)
		if _, err := svc.Create(ctx, req); common.AsServiceError(err).HTTPStatus != http.StatusInternalServerError {
			t.Fatal("expected 500 on lookup error")
		}

		repo = newStubApplicationRepo()
		repo.apps[testDraftAppUUID] = &entity.Application{ApplicationID: testDraftAppUUID, UserID: testUserUUID, ProductCode: "SAVINGS_REGULAR", Status: entity.ApplicationStatusDraft}
		svc = application.NewApplicationService(repo, &stubWorkflowClient{}, validator.New(), 0)
		if _, err := svc.Create(ctx, req); common.AsServiceError(err).HTTPStatus != http.StatusConflict {
			t.Fatal("expected 409 on active duplicate")
		}

		repo = newStubApplicationRepo()
		repo.createErr = data.ErrDuplicateEntry
		svc = application.NewApplicationService(repo, &stubWorkflowClient{}, validator.New(), 0)
		if _, err := svc.Create(ctx, req); common.AsServiceError(err).HTTPStatus != http.StatusConflict {
			t.Fatal("expected 409 on duplicate entry")
		}

		repo = newStubApplicationRepo()
		repo.createErr = errors.New("disk full")
		svc = application.NewApplicationService(repo, &stubWorkflowClient{}, validator.New(), 0)
		if _, err := svc.Create(ctx, req); common.AsServiceError(err).HTTPStatus != http.StatusInternalServerError {
			t.Fatal("expected 500 on create error")
		}

		repo = newStubApplicationRepo()
		svc = application.NewApplicationService(repo, nil, validator.New(), 0)
		if _, err := svc.Create(ctx, req); common.AsServiceError(err).HTTPStatus != http.StatusInternalServerError || len(repo.deletedIDs) != 1 {
			t.Fatal("expected 500 + compensation when workflow client is nil")
		}

		repo = newStubApplicationRepo()
		repo.deleteErr = errors.New("delete fail")
		svc = application.NewApplicationService(repo, &stubWorkflowClient{startErr: errors.New("temporal fail")}, validator.New(), 0)
		if _, err := svc.Create(ctx, req); common.AsServiceError(err).HTTPStatus != http.StatusInternalServerError {
			t.Fatal("expected 500 when workflow start fails")
		}
	})

	t.Run("GetByID and GetCurrentByUserID error and terminal status derivation", func(t *testing.T) {
		repo := newStubApplicationRepo()
		svc := application.NewApplicationService(repo, &stubWorkflowClient{}, validator.New(), 0)

		if _, err := svc.GetByID(ctx, "invalid-uuid"); common.AsServiceError(err).HTTPStatus != http.StatusBadRequest {
			t.Fatal("expected 400 on invalid uuid")
		}
		if _, err := svc.GetByID(ctx, testMissingUUID); common.AsServiceError(err).HTTPStatus != http.StatusNotFound {
			t.Fatal("expected 404 on missing id")
		}
		if _, err := svc.GetCurrentByUserID(ctx, "not-a-uuid"); common.AsServiceError(err).HTTPStatus != http.StatusBadRequest {
			t.Fatal("expected 400 on invalid user uuid")
		}
		if _, err := svc.GetCurrentByUserID(ctx, testUserUUID); common.AsServiceError(err).HTTPStatus != http.StatusNotFound {
			t.Fatal("expected 404 when no active application")
		}

		for _, status := range []entity.ApplicationStatus{
			entity.ApplicationStatusApproved,
			entity.ApplicationStatusRejected,
			entity.ApplicationStatusExpired,
		} {
			repo.apps[testDraftAppUUID] = &entity.Application{ApplicationID: testDraftAppUUID, UserID: testUserUUID, Status: status}
			detail, err := svc.GetByID(ctx, testDraftAppUUID)
			if err != nil || detail.NextStep != application.NextStepNone {
				t.Fatalf("unexpected detail for %s: %+v (err=%v)", status, detail, err)
			}
		}

		repo.apps[testSubAppUUID] = &entity.Application{ApplicationID: testSubAppUUID, UserID: testUserUUID, Status: entity.ApplicationStatusDraft}
		repo.applicants[testSubAppUUID] = &entity.Applicant{ID: 1}
		repo.addresses[testSubAppUUID] = []*entity.Address{{ID: 1}}
		repo.financials[testSubAppUUID] = &entity.FinancialProfile{ID: 1, BeneficialOwnerFlag: false}
		detail, err := svc.GetByID(ctx, testSubAppUUID)
		if err != nil || detail.CurrentStep != entity.StepFinancialCompleted || detail.NextStep != application.NextStepKYCChecks {
			t.Fatalf("expected financial completed -> KYC_CHECKS, got %+v", detail)
		}

		repo.findErr = errors.New("db error")
		if _, err := svc.GetByID(ctx, testDraftAppUUID); common.AsServiceError(err).HTTPStatus != http.StatusInternalServerError {
			t.Fatal("expected 500 on GetByID db error")
		}
		if _, err := svc.GetCurrentByUserID(ctx, testUserUUID); common.AsServiceError(err).HTTPStatus != http.StatusInternalServerError {
			t.Fatal("expected 500 on GetCurrentByUserID db error")
		}
	})

	t.Run("Step validation, non-draft conflict, and repo errors", func(t *testing.T) {
		repo := newStubApplicationRepo()
		repo.apps[testDraftAppUUID] = &entity.Application{ApplicationID: testDraftAppUUID, UserID: testUserUUID, Status: entity.ApplicationStatusDraft}
		repo.apps[testSubAppUUID] = &entity.Application{ApplicationID: testSubAppUUID, UserID: testUserUUID, Status: entity.ApplicationStatusSubmitted}
		wfClient := &stubWorkflowClient{stepErr: errors.New("signal warn")}
		svc := application.NewApplicationService(repo, wfClient, validator.New(), 0)

		// Applicant errors
		if _, err := svc.UpsertApplicant(ctx, testDraftAppUUID, nil); common.AsServiceError(err).HTTPStatus != http.StatusBadRequest {
			t.Fatal("expected 400 nil applicant")
		}
		if _, err := svc.UpsertApplicant(ctx, testDraftAppUUID, &model.UpsertApplicantRequest{}); common.AsServiceError(err).HTTPStatus != http.StatusBadRequest {
			t.Fatal("expected 400 invalid applicant")
		}
		badNat := &model.UpsertApplicantRequest{
			NIK: "1", FullName: "A", PlaceOfBirth: "J", DateOfBirth: "1995-01-01",
			Gender: "M", MaritalStatus: "S", Nationality: "XX", MotherMaidenName: "M", PhoneNumber: "08", Email: "a@b.com",
		}
		if _, err := svc.UpsertApplicant(ctx, testDraftAppUUID, badNat); common.AsServiceError(err).HTTPStatus != http.StatusBadRequest {
			t.Fatal("expected 400 bad nationality")
		}
		badNat.Nationality = entity.NationalityWNI
		badNat.DateOfBirth = "bad"
		if _, err := svc.UpsertApplicant(ctx, testDraftAppUUID, badNat); common.AsServiceError(err).HTTPStatus != http.StatusBadRequest {
			t.Fatal("expected 400 bad dob")
		}
		badNat.DateOfBirth = "1995-01-01"
		if _, err := svc.UpsertApplicant(ctx, "bad-uuid", badNat); common.AsServiceError(err).HTTPStatus != http.StatusBadRequest {
			t.Fatal("expected 400 invalid app uuid")
		}
		if _, err := svc.UpsertApplicant(ctx, testMissingUUID, badNat); common.AsServiceError(err).HTTPStatus != http.StatusNotFound {
			t.Fatal("expected 404 missing app")
		}
		if _, err := svc.UpsertApplicant(ctx, testSubAppUUID, badNat); common.AsServiceError(err).HTTPStatus != http.StatusConflict {
			t.Fatal("expected 409 non-draft app")
		}

		// Addresses errors
		if _, err := svc.UpsertAddresses(ctx, testDraftAppUUID, nil); common.AsServiceError(err).HTTPStatus != http.StatusBadRequest {
			t.Fatal("expected 400 nil addresses")
		}
		if _, err := svc.UpsertAddresses(ctx, testDraftAppUUID, &model.UpsertAddressesRequest{}); common.AsServiceError(err).HTTPStatus != http.StatusBadRequest {
			t.Fatal("expected 400 empty addresses")
		}
		addr := model.AddressInput{AddressType: "BAD", StreetAddress: "S", ProvinceCode: "1", CityCode: "1", DistrictCode: "1", SubdistrictCode: "1", PostalCode: "1"}
		if _, err := svc.UpsertAddresses(ctx, testDraftAppUUID, &model.UpsertAddressesRequest{Addresses: []model.AddressInput{addr}}); common.AsServiceError(err).HTTPStatus != http.StatusBadRequest {
			t.Fatal("expected 400 bad address type")
		}
		addr.AddressType = entity.AddressTypeKTP
		if _, err := svc.UpsertAddresses(ctx, testDraftAppUUID, &model.UpsertAddressesRequest{Addresses: []model.AddressInput{addr, addr}}); common.AsServiceError(err).HTTPStatus != http.StatusBadRequest {
			t.Fatal("expected 400 dup address type")
		}
		if _, err := svc.UpsertAddresses(ctx, testSubAppUUID, &model.UpsertAddressesRequest{Addresses: []model.AddressInput{addr}}); common.AsServiceError(err).HTTPStatus != http.StatusConflict {
			t.Fatal("expected 409 non-draft addresses")
		}

		// Financial profile errors & BO flag false next step
		if _, err := svc.UpsertFinancialProfile(ctx, testDraftAppUUID, nil); common.AsServiceError(err).HTTPStatus != http.StatusBadRequest {
			t.Fatal("expected 400 nil financial")
		}
		if _, err := svc.UpsertFinancialProfile(ctx, testDraftAppUUID, &model.UpsertFinancialProfileRequest{}); common.AsServiceError(err).HTTPStatus != http.StatusBadRequest {
			t.Fatal("expected 400 invalid financial")
		}
		finReq := &model.UpsertFinancialProfileRequest{
			Occupation: "Eng", EmploymentStatus: "FULL", SourceOfFunds: "SAL", MonthlyIncomeRange: "10M", EstimatedMonthlyTransaction: "5M", BeneficialOwnerFlag: false,
		}
		if _, err := svc.UpsertFinancialProfile(ctx, testSubAppUUID, finReq); common.AsServiceError(err).HTTPStatus != http.StatusConflict {
			t.Fatal("expected 409 non-draft financial")
		}
		resp, err := svc.UpsertFinancialProfile(ctx, testDraftAppUUID, finReq)
		if err != nil || resp.NextStep != application.NextStepKYCChecks {
			t.Fatalf("expected NextStep KYC_CHECKS when BO flag false, got %+v (err=%v)", resp, err)
		}

		// Beneficial owners errors
		if _, err := svc.UpsertBeneficialOwners(ctx, testDraftAppUUID, nil); common.AsServiceError(err).HTTPStatus != http.StatusBadRequest {
			t.Fatal("expected 400 nil BO")
		}
		if _, err := svc.UpsertBeneficialOwners(ctx, "bad-uuid", &model.UpsertBeneficialOwnersRequest{}); common.AsServiceError(err).HTTPStatus != http.StatusBadRequest {
			t.Fatal("expected 400 invalid app uuid")
		}
		if _, err := svc.UpsertBeneficialOwners(ctx, testDraftAppUUID, &model.UpsertBeneficialOwnersRequest{}); common.AsServiceError(err).HTTPStatus != http.StatusBadRequest {
			t.Fatal("expected 400 empty BO")
		}
		bo := model.BeneficialOwnerInput{FullName: "A", NIK: "1", DateOfBirth: "bad", Relationship: "F", SourceOfFunds: "B"}
		if _, err := svc.UpsertBeneficialOwners(ctx, testDraftAppUUID, &model.UpsertBeneficialOwnersRequest{BeneficialOwners: []model.BeneficialOwnerInput{bo}}); common.AsServiceError(err).HTTPStatus != http.StatusBadRequest {
			t.Fatal("expected 400 bad BO dob")
		}
		bo.DateOfBirth = "1970-01-01"
		boReq := &model.UpsertBeneficialOwnersRequest{BeneficialOwners: []model.BeneficialOwnerInput{bo}}
		if _, err := svc.UpsertBeneficialOwners(ctx, testMissingUUID, boReq); common.AsServiceError(err).HTTPStatus != http.StatusNotFound {
			t.Fatal("expected 404 missing app for BO")
		}
		if _, err := svc.UpsertBeneficialOwners(ctx, testSubAppUUID, boReq); common.AsServiceError(err).HTTPStatus != http.StatusConflict {
			t.Fatal("expected 409 non-draft app for BO")
		}
		if _, err := svc.UpsertBeneficialOwners(ctx, testDraftAppUUID, boReq); common.AsServiceError(err).HTTPStatus != http.StatusBadRequest {
			t.Fatal("expected 400 when beneficial_owner_flag is false")
		}

		// KYC check errors
		if _, err := svc.CreateKYCCheck(ctx, testDraftAppUUID, nil); common.AsServiceError(err).HTTPStatus != http.StatusBadRequest {
			t.Fatal("expected 400 nil kyc")
		}
		if _, err := svc.CreateKYCCheck(ctx, testDraftAppUUID, &model.CreateKYCCheckRequest{}); common.AsServiceError(err).HTTPStatus != http.StatusBadRequest {
			t.Fatal("expected 400 missing consent")
		}
		now := time.Now().UTC()
		badRisk := entity.RiskRating("EXTREME")
		if _, err := svc.CreateKYCCheck(ctx, testDraftAppUUID, &model.CreateKYCCheckRequest{ConsentAcceptedAt: &now, PrivacyPolicyVersion: "v1", RiskRating: &badRisk}); common.AsServiceError(err).HTTPStatus != http.StatusBadRequest {
			t.Fatal("expected 400 bad risk rating")
		}
		blankRisk := entity.RiskRating("  ")
		if _, err := svc.CreateKYCCheck(ctx, testSubAppUUID, &model.CreateKYCCheckRequest{ConsentAcceptedAt: &now, PrivacyPolicyVersion: "v1", RiskRating: &blankRisk}); common.AsServiceError(err).HTTPStatus != http.StatusConflict {
			t.Fatal("expected 409 non-draft kyc")
		}

		// Repository write errors
		repo.upsertErr = errors.New("write err")
		if _, err := svc.UpsertApplicant(ctx, testDraftAppUUID, badNat); common.AsServiceError(err).HTTPStatus != http.StatusInternalServerError {
			t.Fatal("expected 500 applicant upsert err")
		}
		if _, err := svc.UpsertAddresses(ctx, testDraftAppUUID, &model.UpsertAddressesRequest{Addresses: []model.AddressInput{addr}}); common.AsServiceError(err).HTTPStatus != http.StatusInternalServerError {
			t.Fatal("expected 500 addresses upsert err")
		}
		if _, err := svc.UpsertFinancialProfile(ctx, testDraftAppUUID, finReq); common.AsServiceError(err).HTTPStatus != http.StatusInternalServerError {
			t.Fatal("expected 500 financial upsert err")
		}
		repo.financials[testDraftAppUUID].BeneficialOwnerFlag = true
		if _, err := svc.UpsertBeneficialOwners(ctx, testDraftAppUUID, boReq); common.AsServiceError(err).HTTPStatus != http.StatusInternalServerError {
			t.Fatal("expected 500 BO upsert err")
		}
		if _, err := svc.CreateKYCCheck(ctx, testDraftAppUUID, &model.CreateKYCCheckRequest{ConsentAcceptedAt: &now, PrivacyPolicyVersion: "v1"}); common.AsServiceError(err).HTTPStatus != http.StatusInternalServerError {
			t.Fatal("expected 500 kyc create err")
		}

		// Repo lookup error
		repo.upsertErr = nil
		repo.findErr = errors.New("read err")
		if _, err := svc.UpsertApplicant(ctx, testDraftAppUUID, badNat); common.AsServiceError(err).HTTPStatus != http.StatusInternalServerError {
			t.Fatal("expected 500 on requireDraft lookup err")
		}
		if _, err := svc.UpsertBeneficialOwners(ctx, testDraftAppUUID, boReq); common.AsServiceError(err).HTTPStatus != http.StatusInternalServerError {
			t.Fatal("expected 500 on BO lookup err")
		}
	})

	t.Run("Submit error branches", func(t *testing.T) {
		repo := newStubApplicationRepo()
		repo.apps[testDraftAppUUID] = &entity.Application{ApplicationID: testDraftAppUUID, UserID: testUserUUID, Status: entity.ApplicationStatusDraft}
		repo.apps[testSubAppUUID] = &entity.Application{ApplicationID: testSubAppUUID, UserID: testUserUUID, Status: entity.ApplicationStatusSubmitted}
		wfClient := &stubWorkflowClient{}
		svc := application.NewApplicationService(repo, wfClient, validator.New(), 0)

		if _, err := svc.Submit(ctx, "bad-uuid"); common.AsServiceError(err).HTTPStatus != http.StatusBadRequest {
			t.Fatal("expected 400 on invalid uuid")
		}
		if _, err := svc.Submit(ctx, testMissingUUID); common.AsServiceError(err).HTTPStatus != http.StatusNotFound {
			t.Fatal("expected 404 on missing app")
		}
		if _, err := svc.Submit(ctx, testSubAppUUID); common.AsServiceError(err).HTTPStatus != http.StatusConflict {
			t.Fatal("expected 409 on non-draft app")
		}
		if _, err := svc.Submit(ctx, testDraftAppUUID); common.AsServiceError(err).HTTPStatus != http.StatusBadRequest {
			t.Fatal("expected 400 when steps incomplete")
		}
		repo.applicants[testDraftAppUUID] = &entity.Applicant{ID: 1}
		repo.addresses[testDraftAppUUID] = []*entity.Address{{ID: 1}}
		repo.financials[testDraftAppUUID] = &entity.FinancialProfile{ID: 1, BeneficialOwnerFlag: true}
		if _, err := svc.Submit(ctx, testDraftAppUUID); common.AsServiceError(err).HTTPStatus != http.StatusBadRequest {
			t.Fatal("expected 400 when BO missing and KYC missing")
		}
		now := time.Now().UTC()
		repo.owners[testDraftAppUUID] = []*entity.BeneficialOwner{{ID: 1}}
		repo.kycChecks[testDraftAppUUID] = []*entity.KYCCheck{{ID: 1, ConsentAcceptedAt: &now}}

		svcNilWf := application.NewApplicationService(repo, nil, validator.New(), 0)
		if _, err := svcNilWf.Submit(ctx, testDraftAppUUID); common.AsServiceError(err).HTTPStatus != http.StatusInternalServerError {
			t.Fatal("expected 500 on nil workflow client")
		}
		wfClient.submitErr = errors.New("signal failed")
		if _, err := svc.Submit(ctx, testDraftAppUUID); common.AsServiceError(err).HTTPStatus != http.StatusInternalServerError {
			t.Fatal("expected 500 on submit signal error")
		}
		wfClient.submitErr = nil
		repo.updateErr = errors.New("update failed")
		if _, err := svc.Submit(ctx, testDraftAppUUID); common.AsServiceError(err).HTTPStatus != http.StatusInternalServerError {
			t.Fatal("expected 500 on update status error")
		}
		repo.findErr = errors.New("db err")
		if _, err := svc.Submit(ctx, testDraftAppUUID); common.AsServiceError(err).HTTPStatus != http.StatusInternalServerError {
			t.Fatal("expected 500 on submit load error")
		}
	})
}
