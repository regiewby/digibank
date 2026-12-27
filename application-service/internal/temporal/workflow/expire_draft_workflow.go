package workflow

import (
	"time"

	"github.com/regiewby/digibank/application-service/internal/temporal/activity"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

type ExpireDraftWorkflowInput struct {
	ExpiryDuration time.Duration
}

type ExpireDraftWorkflowResult struct {
	ExpiredCount int64     `json:"expired_count"`
	ExpiredIDs   []string  `json:"expired_ids,omitempty"`
	CutoffTime   time.Time `json:"cutoff_time"`
}

// ExpireDraftApplicationsWorkflow is a scheduled Temporal cron workflow that expires
// all DRAFT applications older than ExpiryDuration (default 48 hours).
func ExpireDraftApplicationsWorkflow(ctx workflow.Context, input ExpireDraftWorkflowInput) (ExpireDraftWorkflowResult, error) {
	expiry := input.ExpiryDuration
	if expiry <= 0 {
		expiry = DefaultDraftTimeout
	}

	cutoff := workflow.Now(ctx).Add(-expiry)

	actCtx := workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: time.Minute,
		RetryPolicy: &temporal.RetryPolicy{
			InitialInterval:    time.Second,
			BackoffCoefficient: 2.0,
			MaximumInterval:    30 * time.Second,
			MaximumAttempts:    3,
		},
	})

	var act *activity.ApplicationActivity
	var actRes activity.ExpireStaleDraftsResult
	if err := workflow.ExecuteActivity(actCtx, act.ExpireStaleDraftApplications, activity.ExpireStaleDraftsInput{
		CutoffTime: cutoff,
	}).Get(ctx, &actRes); err != nil {
		return ExpireDraftWorkflowResult{}, err
	}

	return ExpireDraftWorkflowResult{
		ExpiredCount: actRes.ExpiredCount,
		ExpiredIDs:   actRes.ExpiredIDs,
		CutoffTime:   cutoff,
	}, nil
}
