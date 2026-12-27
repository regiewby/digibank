package temporal_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/regiewby/digibank/application-service/internal/entity"
	"github.com/regiewby/digibank/application-service/internal/temporal"
	"github.com/regiewby/digibank/application-service/internal/temporal/workflow"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/mocks"
)

const (
	clientAppUUID1 = "9d84208e-7f7c-4f25-a4f1-61ab44d3e901"
	clientAppUUID2 = "9d84208e-7f7c-4f25-a4f1-61ab44d3e902"
	clientAppUUID3 = "9d84208e-7f7c-4f25-a4f1-61ab44d3e903"
)

type fakeEncodedValue struct {
	state workflow.ApplicationWorkflowState
	err   error
}

func (f fakeEncodedValue) HasValue() bool { return f.err == nil }

func (f fakeEncodedValue) Get(valuePtr any) error {
	if f.err != nil {
		return f.err
	}
	if ptr, ok := valuePtr.(*workflow.ApplicationWorkflowState); ok {
		*ptr = f.state
	}
	return nil
}

func TestTemporalWorkflowClient(t *testing.T) {
	ctx := context.Background()

	t.Run("returns error when sdk client is nil across all methods", func(t *testing.T) {
		wfClient := temporal.NewWorkflowClient(nil, "application-onboarding-queue")

		_, err := wfClient.StartApplicationWorkflow(ctx, workflow.ApplicationWorkflowInput{ApplicationID: clientAppUUID1})
		require.Error(t, err)
		require.Error(t, wfClient.SignalStepUpdated(ctx, clientAppUUID1, entity.StepApplicantCompleted))
		require.Error(t, wfClient.SignalSubmitApplication(ctx, clientAppUUID1))
		require.Error(t, wfClient.SignalExpireApplication(ctx, clientAppUUID1))
		_, err = wfClient.QueryApplicationState(ctx, clientAppUUID1)
		require.Error(t, err)
		require.Error(t, wfClient.EnsureExpireDraftCronWorkflow(ctx, "0 * * * *", 48*time.Hour))
	})

	t.Run("starts application workflow with deterministic ID and task queue", func(t *testing.T) {
		mockClient := &mocks.Client{}
		mockRun := &mocks.WorkflowRun{}
		expectedWFID := "application-onboarding-" + clientAppUUID1
		mockRun.On("GetID").Return(expectedWFID)
		mockRun.On("GetRunID").Return("run-xyz")

		input := workflow.ApplicationWorkflowInput{
			ApplicationID: clientAppUUID1,
			UserID:        "24e78151-4b7a-41a7-af42-58e162dd0085",
			ProductCode:   "SAVINGS_REGULAR",
			AccountType:   "INDIVIDUAL",
		}
		mockClient.On("ExecuteWorkflow",
			ctx,
			client.StartWorkflowOptions{
				ID:        expectedWFID,
				TaskQueue: "application-onboarding-queue",
			},
			mock.Anything,
			input,
		).Return(mockRun, nil).Once()

		wfClient := temporal.NewWorkflowClient(mockClient, "application-onboarding-queue")
		exec, err := wfClient.StartApplicationWorkflow(ctx, input)
		require.NoError(t, err)
		require.Equal(t, expectedWFID, exec.WorkflowID)
		require.Equal(t, "run-xyz", exec.RunID)
		mockClient.AssertExpectations(t)
	})

	t.Run("propagates ExecuteWorkflow error", func(t *testing.T) {
		mockClient := &mocks.Client{}
		mockClient.On("ExecuteWorkflow", ctx, mock.Anything, mock.Anything, mock.Anything).
			Return(nil, errors.New("connection refused")).Once()

		wfClient := temporal.NewWorkflowClient(mockClient, "application-onboarding-queue")
		_, err := wfClient.StartApplicationWorkflow(ctx, workflow.ApplicationWorkflowInput{ApplicationID: clientAppUUID1})
		require.Error(t, err)
	})

	t.Run("signals step update, submit, and expire", func(t *testing.T) {
		mockClient := &mocks.Client{}
		wfID := "application-onboarding-" + clientAppUUID1
		mockClient.On("SignalWorkflow", ctx, wfID, "", workflow.SignalUpdateStep, workflow.UpdateStepSignal{Step: entity.StepApplicantCompleted}).Return(nil).Once()
		mockClient.On("SignalWorkflow", ctx, wfID, "", workflow.SignalSubmitApplication, workflow.SubmitApplicationSignal{}).Return(nil).Once()
		mockClient.On("SignalWorkflow", ctx, wfID, "", workflow.SignalExpireApplication, workflow.ExpireApplicationSignal{Reason: "DRAFT_EXPIRED"}).Return(nil).Once()

		wfClient := temporal.NewWorkflowClient(mockClient, "application-onboarding-queue")
		require.NoError(t, wfClient.SignalStepUpdated(ctx, clientAppUUID1, entity.StepApplicantCompleted))
		require.NoError(t, wfClient.SignalSubmitApplication(ctx, clientAppUUID1))
		require.NoError(t, wfClient.SignalExpireApplication(ctx, clientAppUUID1))
		mockClient.AssertExpectations(t)
	})

	t.Run("queries application workflow state", func(t *testing.T) {
		mockClient := &mocks.Client{}
		expected := workflow.ApplicationWorkflowState{
			ApplicationID: clientAppUUID1,
			Status:        entity.ApplicationStatusDraft,
			CurrentStep:   entity.StepAddressCompleted,
		}
		mockClient.On("QueryWorkflow", ctx, "application-onboarding-"+clientAppUUID1, "", workflow.QueryGetApplicationState).
			Return(fakeEncodedValue{state: expected}, nil).Once()

		wfClient := temporal.NewWorkflowClient(mockClient, "application-onboarding-queue")
		state, err := wfClient.QueryApplicationState(ctx, clientAppUUID1)
		require.NoError(t, err)
		require.Equal(t, entity.StepAddressCompleted, state.CurrentStep)

		mockClient.On("QueryWorkflow", ctx, "application-onboarding-"+clientAppUUID2, "", workflow.QueryGetApplicationState).
			Return(fakeEncodedValue{err: errors.New("decode err")}, nil).Once()
		_, err = wfClient.QueryApplicationState(ctx, clientAppUUID2)
		require.Error(t, err)

		mockClient.On("QueryWorkflow", ctx, "application-onboarding-"+clientAppUUID3, "", workflow.QueryGetApplicationState).
			Return(nil, errors.New("not found")).Once()
		_, err = wfClient.QueryApplicationState(ctx, clientAppUUID3)
		require.Error(t, err)
	})

	t.Run("ensures expire draft cron workflow idempotently", func(t *testing.T) {
		mockClient := &mocks.Client{}
		mockRun := &mocks.WorkflowRun{}

		mockClient.On("ExecuteWorkflow",
			ctx,
			client.StartWorkflowOptions{
				ID:           temporal.ExpireDraftCronWorkflowID,
				TaskQueue:    "application-onboarding-queue",
				CronSchedule: "0 * * * *",
			},
			mock.Anything,
			workflow.ExpireDraftWorkflowInput{ExpiryDuration: 48 * time.Hour},
		).Return(mockRun, nil).Once()

		wfClient := temporal.NewWorkflowClient(mockClient, "application-onboarding-queue")
		require.NoError(t, wfClient.EnsureExpireDraftCronWorkflow(ctx, "0 * * * *", 48*time.Hour))

		mockClient.On("ExecuteWorkflow", ctx, mock.Anything, mock.Anything, mock.Anything).
			Return(nil, serviceerror.NewWorkflowExecutionAlreadyStarted("already running", "", "")).Once()
		require.NoError(t, wfClient.EnsureExpireDraftCronWorkflow(ctx, "0 * * * *", 48*time.Hour))

		mockClient.On("ExecuteWorkflow", ctx, mock.Anything, mock.Anything, mock.Anything).
			Return(nil, errors.New("server unavailable")).Once()
		require.Error(t, wfClient.EnsureExpireDraftCronWorkflow(ctx, "0 * * * *", 48*time.Hour))
	})
}
