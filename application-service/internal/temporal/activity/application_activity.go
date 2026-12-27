package activity

import (
	"context"
	"fmt"
	"time"

	"github.com/regiewby/digibank/application-service/internal/entity"
	"github.com/regiewby/digibank/application-service/internal/repository"
	"github.com/regiewby/digibank/common/slog"
)

const activityLogTag = "temporal.activity"

type ExpireSignaler interface {
	SignalExpireApplication(ctx context.Context, applicationID string) error
}

type UpdateApplicationStatusInput struct {
	ApplicationID string
	Status        entity.ApplicationStatus
	SubmittedAt   *time.Time
}

type ExpireStaleDraftsInput struct {
	CutoffTime time.Time
}

type ExpireStaleDraftsResult struct {
	ExpiredCount int64
	ExpiredIDs   []string
}

type ApplicationActivity struct {
	ApplicationRepository repository.ApplicationRepository
	ExpireSignaler        ExpireSignaler
}

func NewApplicationActivity(repo repository.ApplicationRepository, signaler ExpireSignaler) *ApplicationActivity {
	return &ApplicationActivity{
		ApplicationRepository: repo,
		ExpireSignaler:        signaler,
	}
}

// UpdateApplicationStatus persists an application state transition triggered by the Temporal state machine.
func (a *ApplicationActivity) UpdateApplicationStatus(ctx context.Context, input UpdateApplicationStatusInput) error {
	if !input.Status.IsValid() {
		return fmt.Errorf("invalid application status: %q", input.Status)
	}

	if err := a.ApplicationRepository.UpdateStatus(ctx, input.ApplicationID, input.Status, input.SubmittedAt); err != nil {
		return fmt.Errorf("update application %s status to %s: %w", input.ApplicationID, input.Status, err)
	}

	return nil
}

// ExpireStaleDraftApplications expires all DRAFT applications created before CutoffTime
// and signals their active Temporal workflows so DB and state machines remain consistent.
func (a *ApplicationActivity) ExpireStaleDraftApplications(ctx context.Context, input ExpireStaleDraftsInput) (ExpireStaleDraftsResult, error) {
	ids, err := a.ApplicationRepository.FindExpiredDraftIDs(ctx, input.CutoffTime)
	if err != nil {
		return ExpireStaleDraftsResult{}, fmt.Errorf("find expired draft applications: %w", err)
	}
	if len(ids) == 0 {
		return ExpireStaleDraftsResult{}, nil
	}

	count, err := a.ApplicationRepository.ExpireDraftApplications(ctx, input.CutoffTime)
	if err != nil {
		return ExpireStaleDraftsResult{}, fmt.Errorf("expire draft applications: %w", err)
	}

	if a.ExpireSignaler != nil {
		for _, id := range ids {
			if err := a.ExpireSignaler.SignalExpireApplication(ctx, id); err != nil {
				slog.FromContext(ctx).Warn(activityLogTag, "failed to signal expired application workflow",
					slog.String("application_id", id),
					slog.Err(err),
				)
			}
		}
	}

	return ExpireStaleDraftsResult{
		ExpiredCount: count,
		ExpiredIDs:   ids,
	}, nil
}
