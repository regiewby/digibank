package activity_test

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/regiewby/digibank/application-service/internal/entity"
	"github.com/regiewby/digibank/application-service/internal/temporal/activity"
	"github.com/regiewby/digibank/common/slog"
)

const (
	testAppUUID1 = "9d84208e-7f7c-4f25-a4f1-61ab44d3e901"
	testAppUUID2 = "9d84208e-7f7c-4f25-a4f1-61ab44d3e902"
)

type stubRepo struct {
	updateErr     error
	findExpErr    error
	expireErr     error
	expiredIDs    []string
	expiredCount  int64
	lastID        string
	lastStatus    entity.ApplicationStatus
	lastSubmitted *time.Time
}

func (s *stubRepo) Create(_ context.Context, _ *entity.Application) error { return nil }
func (s *stubRepo) FindByApplicationID(_ context.Context, _ string) (*entity.Application, error) {
	return nil, nil
}
func (s *stubRepo) FindFullByApplicationID(_ context.Context, _ string) (*entity.ApplicationAggregate, error) {
	return nil, nil
}
func (s *stubRepo) FindActiveByUserID(_ context.Context, _ string) (*entity.ApplicationAggregate, error) {
	return nil, nil
}
func (s *stubRepo) FindActiveByUserAndProduct(_ context.Context, _ string, _ string) (*entity.Application, error) {
	return nil, nil
}
func (s *stubRepo) UpsertApplicant(_ context.Context, _ *entity.Applicant) error { return nil }
func (s *stubRepo) ReplaceAddresses(_ context.Context, _ string, _ []*entity.Address) error {
	return nil
}
func (s *stubRepo) UpsertFinancialProfile(_ context.Context, _ *entity.FinancialProfile) error {
	return nil
}
func (s *stubRepo) ReplaceBeneficialOwners(_ context.Context, _ string, _ []*entity.BeneficialOwner) error {
	return nil
}
func (s *stubRepo) CreateKYCCheck(_ context.Context, _ *entity.KYCCheck) error { return nil }
func (s *stubRepo) Delete(_ context.Context, _ string) error                   { return nil }
func (s *stubRepo) UpdateStatus(_ context.Context, id string, status entity.ApplicationStatus, submittedAt *time.Time) error {
	s.lastID = id
	s.lastStatus = status
	s.lastSubmitted = submittedAt
	return s.updateErr
}
func (s *stubRepo) FindExpiredDraftIDs(_ context.Context, _ time.Time) ([]string, error) {
	if s.findExpErr != nil {
		return nil, s.findExpErr
	}
	return s.expiredIDs, nil
}
func (s *stubRepo) ExpireDraftApplications(_ context.Context, _ time.Time) (int64, error) {
	if s.expireErr != nil {
		return 0, s.expireErr
	}
	return s.expiredCount, nil
}

type stubSignaler struct {
	signaled []string
	err      error
}

func (s *stubSignaler) SignalExpireApplication(_ context.Context, id string) error {
	s.signaled = append(s.signaled, id)
	return s.err
}

func TestApplicationActivity_UpdateApplicationStatus(t *testing.T) {
	ctx := context.Background()

	t.Run("updates status successfully", func(t *testing.T) {
		repo := &stubRepo{}
		act := activity.NewApplicationActivity(repo, nil)
		now := time.Now()

		err := act.UpdateApplicationStatus(ctx, activity.UpdateApplicationStatusInput{
			ApplicationID: testAppUUID1,
			Status:        entity.ApplicationStatusSubmitted,
			SubmittedAt:   &now,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if repo.lastID != testAppUUID1 || repo.lastStatus != entity.ApplicationStatusSubmitted || repo.lastSubmitted == nil {
			t.Fatalf("unexpected update args: id=%s status=%s submitted=%v", repo.lastID, repo.lastStatus, repo.lastSubmitted)
		}
	})

	t.Run("returns error for invalid status", func(t *testing.T) {
		act := activity.NewApplicationActivity(&stubRepo{}, nil)
		if err := act.UpdateApplicationStatus(ctx, activity.UpdateApplicationStatusInput{
			ApplicationID: testAppUUID1,
			Status:        entity.ApplicationStatus("UNKNOWN"),
		}); err == nil {
			t.Fatal("expected error for invalid status")
		}
	})

	t.Run("propagates repository error", func(t *testing.T) {
		repo := &stubRepo{updateErr: errors.New("db error")}
		act := activity.NewApplicationActivity(repo, nil)
		if err := act.UpdateApplicationStatus(ctx, activity.UpdateApplicationStatusInput{
			ApplicationID: testAppUUID1,
			Status:        entity.ApplicationStatusApproved,
		}); err == nil {
			t.Fatal("expected repository error")
		}
	})
}

func TestApplicationActivity_ExpireStaleDraftApplications(t *testing.T) {
	logger := slog.New(slog.Config{LogLevel: 2, LogFormat: "text", Output: io.Discard})
	ctx := slog.NewContext(context.Background(), logger)
	cutoff := time.Now().Add(-48 * time.Hour)

	t.Run("returns zero when no expired drafts found", func(t *testing.T) {
		act := activity.NewApplicationActivity(&stubRepo{}, &stubSignaler{})
		res, err := act.ExpireStaleDraftApplications(ctx, activity.ExpireStaleDraftsInput{CutoffTime: cutoff})
		if err != nil || res.ExpiredCount != 0 || len(res.ExpiredIDs) != 0 {
			t.Fatalf("unexpected result: %+v (err=%v)", res, err)
		}
	})

	t.Run("expires stale drafts and signals workflows", func(t *testing.T) {
		repo := &stubRepo{expiredIDs: []string{testAppUUID1, testAppUUID2}, expiredCount: 2}
		sig := &stubSignaler{}
		act := activity.NewApplicationActivity(repo, sig)

		res, err := act.ExpireStaleDraftApplications(ctx, activity.ExpireStaleDraftsInput{CutoffTime: cutoff})
		if err != nil || res.ExpiredCount != 2 || len(sig.signaled) != 2 {
			t.Fatalf("unexpected result: %+v, signaled=%v (err=%v)", res, sig.signaled, err)
		}
	})

	t.Run("succeeds even if signaling a workflow fails", func(t *testing.T) {
		repo := &stubRepo{expiredIDs: []string{testAppUUID1}, expiredCount: 1}
		sig := &stubSignaler{err: errors.New("workflow already completed")}
		act := activity.NewApplicationActivity(repo, sig)

		res, err := act.ExpireStaleDraftApplications(ctx, activity.ExpireStaleDraftsInput{CutoffTime: cutoff})
		if err != nil || res.ExpiredCount != 1 {
			t.Fatalf("expected success despite signal warning, got %+v (err=%v)", res, err)
		}
	})

	t.Run("propagates find and update errors", func(t *testing.T) {
		actFindErr := activity.NewApplicationActivity(&stubRepo{findExpErr: errors.New("db err")}, nil)
		if _, err := actFindErr.ExpireStaleDraftApplications(ctx, activity.ExpireStaleDraftsInput{CutoffTime: cutoff}); err == nil {
			t.Fatal("expected find error")
		}

		actExpErr := activity.NewApplicationActivity(&stubRepo{expiredIDs: []string{testAppUUID1}, expireErr: errors.New("update err")}, nil)
		if _, err := actExpErr.ExpireStaleDraftApplications(ctx, activity.ExpireStaleDraftsInput{CutoffTime: cutoff}); err == nil {
			t.Fatal("expected expire update error")
		}
	})
}
