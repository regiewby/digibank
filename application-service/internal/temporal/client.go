package temporal

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/regiewby/digibank/application-service/internal/entity"
	"github.com/regiewby/digibank/application-service/internal/temporal/workflow"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/sdk/client"
)

const ExpireDraftCronWorkflowID = "expire-draft-applications-cron"

type WorkflowExecution struct {
	WorkflowID string
	RunID      string
}

//go:generate mockery --name=WorkflowClient --output=./mock --outpkg=mock --filename=mock_workflow_client.go
type WorkflowClient interface {
	StartApplicationWorkflow(ctx context.Context, input workflow.ApplicationWorkflowInput) (*WorkflowExecution, error)
	SignalStepUpdated(ctx context.Context, applicationID string, step entity.OnboardingStep) error
	SignalSubmitApplication(ctx context.Context, applicationID string) error
	SignalExpireApplication(ctx context.Context, applicationID string) error
	QueryApplicationState(ctx context.Context, applicationID string) (*workflow.ApplicationWorkflowState, error)
	EnsureExpireDraftCronWorkflow(ctx context.Context, cronSchedule string, expiryDuration time.Duration) error
}

type TemporalWorkflowClient struct {
	client    client.Client
	taskQueue string
}

func NewWorkflowClient(c client.Client, taskQueue string) WorkflowClient {
	return &TemporalWorkflowClient{
		client:    c,
		taskQueue: taskQueue,
	}
}

func ApplicationWorkflowID(applicationID string) string {
	return fmt.Sprintf("application-onboarding-%s", applicationID)
}

func (c *TemporalWorkflowClient) StartApplicationWorkflow(ctx context.Context, input workflow.ApplicationWorkflowInput) (*WorkflowExecution, error) {
	if c.client == nil {
		return nil, fmt.Errorf("temporal client is not initialized")
	}

	options := client.StartWorkflowOptions{
		ID:        ApplicationWorkflowID(input.ApplicationID),
		TaskQueue: c.taskQueue,
	}

	run, err := c.client.ExecuteWorkflow(ctx, options, workflow.ApplicationOnboardingWorkflow, input)
	if err != nil {
		return nil, fmt.Errorf("start application onboarding workflow: %w", err)
	}

	return &WorkflowExecution{
		WorkflowID: run.GetID(),
		RunID:      run.GetRunID(),
	}, nil
}

func (c *TemporalWorkflowClient) SignalStepUpdated(ctx context.Context, applicationID string, step entity.OnboardingStep) error {
	if c.client == nil {
		return fmt.Errorf("temporal client is not initialized")
	}
	return c.client.SignalWorkflow(ctx, ApplicationWorkflowID(applicationID), "", workflow.SignalUpdateStep, workflow.UpdateStepSignal{
		Step: step,
	})
}

func (c *TemporalWorkflowClient) SignalSubmitApplication(ctx context.Context, applicationID string) error {
	if c.client == nil {
		return fmt.Errorf("temporal client is not initialized")
	}
	return c.client.SignalWorkflow(ctx, ApplicationWorkflowID(applicationID), "", workflow.SignalSubmitApplication, workflow.SubmitApplicationSignal{})
}

func (c *TemporalWorkflowClient) SignalExpireApplication(ctx context.Context, applicationID string) error {
	if c.client == nil {
		return fmt.Errorf("temporal client is not initialized")
	}
	return c.client.SignalWorkflow(ctx, ApplicationWorkflowID(applicationID), "", workflow.SignalExpireApplication, workflow.ExpireApplicationSignal{
		Reason: "DRAFT_EXPIRED",
	})
}

func (c *TemporalWorkflowClient) QueryApplicationState(ctx context.Context, applicationID string) (*workflow.ApplicationWorkflowState, error) {
	if c.client == nil {
		return nil, fmt.Errorf("temporal client is not initialized")
	}
	val, err := c.client.QueryWorkflow(ctx, ApplicationWorkflowID(applicationID), "", workflow.QueryGetApplicationState)
	if err != nil {
		return nil, fmt.Errorf("query application workflow state: %w", err)
	}
	var state workflow.ApplicationWorkflowState
	if err := val.Get(&state); err != nil {
		return nil, fmt.Errorf("decode application workflow state: %w", err)
	}
	return &state, nil
}

func (c *TemporalWorkflowClient) EnsureExpireDraftCronWorkflow(ctx context.Context, cronSchedule string, expiryDuration time.Duration) error {
	if c.client == nil {
		return fmt.Errorf("temporal client is not initialized")
	}

	options := client.StartWorkflowOptions{
		ID:           ExpireDraftCronWorkflowID,
		TaskQueue:    c.taskQueue,
		CronSchedule: cronSchedule,
	}

	_, err := c.client.ExecuteWorkflow(ctx, options, workflow.ExpireDraftApplicationsWorkflow, workflow.ExpireDraftWorkflowInput{
		ExpiryDuration: expiryDuration,
	})
	if err != nil {
		var alreadyStarted *serviceerror.WorkflowExecutionAlreadyStarted
		if errors.As(err, &alreadyStarted) {
			return nil
		}
		return fmt.Errorf("start expire draft cron workflow: %w", err)
	}
	return nil
}
