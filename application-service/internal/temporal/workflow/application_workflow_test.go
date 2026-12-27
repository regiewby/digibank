package workflow_test

import (
	"errors"
	"testing"
	"time"

	"github.com/regiewby/digibank/application-service/internal/entity"
	"github.com/regiewby/digibank/application-service/internal/temporal/activity"
	"github.com/regiewby/digibank/application-service/internal/temporal/workflow"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/testsuite"
)

const (
	wfAppUUID1 = "9d84208e-7f7c-4f25-a4f1-61ab44d3e901"
	wfAppUUID2 = "9d84208e-7f7c-4f25-a4f1-61ab44d3e902"
	wfAppUUID3 = "9d84208e-7f7c-4f25-a4f1-61ab44d3e903"
	wfAppUUID4 = "9d84208e-7f7c-4f25-a4f1-61ab44d3e904"
	wfAppUUID5 = "9d84208e-7f7c-4f25-a4f1-61ab44d3e905"
)

func TestApplicationOnboardingWorkflow_StepUpdatesAndDraftToApproved(t *testing.T) {
	var ts testsuite.WorkflowTestSuite
	env := ts.NewTestWorkflowEnvironment()

	var act *activity.ApplicationActivity
	env.OnActivity(act.UpdateApplicationStatus, mock.Anything, mock.MatchedBy(func(in activity.UpdateApplicationStatusInput) bool {
		return in.ApplicationID == wfAppUUID1 && in.Status == entity.ApplicationStatusSubmitted && in.SubmittedAt != nil
	})).Return(nil).Once()

	env.OnActivity(act.UpdateApplicationStatus, mock.Anything, mock.MatchedBy(func(in activity.UpdateApplicationStatusInput) bool {
		return in.ApplicationID == wfAppUUID1 && in.Status == entity.ApplicationStatusApproved && in.SubmittedAt == nil
	})).Return(nil).Once()

	env.RegisterDelayedCallback(func() {
		env.SignalWorkflow(workflow.SignalUpdateStep, workflow.UpdateStepSignal{Step: entity.StepApplicantCompleted})
		env.SignalWorkflow(workflow.SignalUpdateStep, workflow.UpdateStepSignal{Step: entity.OnboardingStep("INVALID")})
		env.SignalWorkflow(workflow.SignalApproveApplication, workflow.ApproveApplicationSignal{})
	}, time.Second)

	env.RegisterDelayedCallback(func() {
		val, err := env.QueryWorkflow(workflow.QueryGetApplicationState)
		require.NoError(t, err)
		var state workflow.ApplicationWorkflowState
		require.NoError(t, val.Get(&state))
		require.Equal(t, entity.ApplicationStatusDraft, state.Status)
		require.Equal(t, entity.StepApplicantCompleted, state.CurrentStep)

		env.SignalWorkflow(workflow.SignalSubmitApplication, workflow.SubmitApplicationSignal{})
	}, 2*time.Second)

	env.RegisterDelayedCallback(func() {
		env.SignalWorkflow(workflow.SignalSubmitApplication, workflow.SubmitApplicationSignal{})
		env.SignalWorkflow(workflow.SignalExpireApplication, workflow.ExpireApplicationSignal{})
	}, 3*time.Second)

	env.RegisterDelayedCallback(func() {
		env.SignalWorkflow(workflow.SignalApproveApplication, workflow.ApproveApplicationSignal{})
	}, 4*time.Second)

	env.ExecuteWorkflow(workflow.ApplicationOnboardingWorkflow, workflow.ApplicationWorkflowInput{
		ApplicationID: wfAppUUID1,
		UserID:        "24e78151-4b7a-41a7-af42-58e162dd0085",
		ProductCode:   "SAVINGS_REGULAR",
		AccountType:   "INDIVIDUAL",
	})

	require.True(t, env.IsWorkflowCompleted())
	require.NoError(t, env.GetWorkflowError())

	var result workflow.ApplicationWorkflowState
	require.NoError(t, env.GetWorkflowResult(&result))
	require.Equal(t, entity.ApplicationStatusApproved, result.Status)
	require.Equal(t, entity.StepApproved, result.CurrentStep)
	env.AssertExpectations(t)
}

func TestApplicationOnboardingWorkflow_DraftToRejected(t *testing.T) {
	var ts testsuite.WorkflowTestSuite
	env := ts.NewTestWorkflowEnvironment()

	var act *activity.ApplicationActivity
	env.OnActivity(act.UpdateApplicationStatus, mock.Anything, mock.MatchedBy(func(in activity.UpdateApplicationStatusInput) bool {
		return in.ApplicationID == wfAppUUID2 && in.Status == entity.ApplicationStatusRejected
	})).Return(nil).Once()

	env.RegisterDelayedCallback(func() {
		env.SignalWorkflow(workflow.SignalRejectApplication, workflow.RejectApplicationSignal{
			Reason: "USER_CANCELED",
		})
	}, time.Second)

	env.ExecuteWorkflow(workflow.ApplicationOnboardingWorkflow, workflow.ApplicationWorkflowInput{
		ApplicationID: wfAppUUID2,
		UserID:        "24e78151-4b7a-41a7-af42-58e162dd0086",
		ProductCode:   "SAVINGS_REGULAR",
		AccountType:   "INDIVIDUAL",
		DraftTimeout:  48 * time.Hour,
	})

	require.True(t, env.IsWorkflowCompleted())
	require.NoError(t, env.GetWorkflowError())

	var result workflow.ApplicationWorkflowState
	require.NoError(t, env.GetWorkflowResult(&result))
	require.Equal(t, entity.ApplicationStatusRejected, result.Status)
	require.Equal(t, entity.StepRejected, result.CurrentStep)
	require.Equal(t, "USER_CANCELED", result.Reason)
	env.AssertExpectations(t)
}

func TestApplicationOnboardingWorkflow_ExpireSignalFromCron(t *testing.T) {
	var ts testsuite.WorkflowTestSuite
	env := ts.NewTestWorkflowEnvironment()

	var act *activity.ApplicationActivity
	env.OnActivity(act.UpdateApplicationStatus, mock.Anything, mock.MatchedBy(func(in activity.UpdateApplicationStatusInput) bool {
		return in.ApplicationID == wfAppUUID3 && in.Status == entity.ApplicationStatusExpired
	})).Return(nil).Once()

	env.RegisterDelayedCallback(func() {
		env.SignalWorkflow(workflow.SignalExpireApplication, workflow.ExpireApplicationSignal{})
	}, time.Second)

	env.ExecuteWorkflow(workflow.ApplicationOnboardingWorkflow, workflow.ApplicationWorkflowInput{
		ApplicationID: wfAppUUID3,
		UserID:        "24e78151-4b7a-41a7-af42-58e162dd0086",
		ProductCode:   "SAVINGS_REGULAR",
		AccountType:   "INDIVIDUAL",
		DraftTimeout:  48 * time.Hour,
	})

	require.True(t, env.IsWorkflowCompleted())
	require.NoError(t, env.GetWorkflowError())

	var result workflow.ApplicationWorkflowState
	require.NoError(t, env.GetWorkflowResult(&result))
	require.Equal(t, entity.ApplicationStatusExpired, result.Status)
	require.Equal(t, entity.StepExpired, result.CurrentStep)
	require.Equal(t, "DRAFT_EXPIRED", result.Reason)
	env.AssertExpectations(t)
}

func TestApplicationOnboardingWorkflow_DraftExpiresAutomaticallyAfter48Hours(t *testing.T) {
	var ts testsuite.WorkflowTestSuite
	env := ts.NewTestWorkflowEnvironment()

	var act *activity.ApplicationActivity
	env.OnActivity(act.UpdateApplicationStatus, mock.Anything, mock.MatchedBy(func(in activity.UpdateApplicationStatusInput) bool {
		return in.ApplicationID == wfAppUUID4 && in.Status == entity.ApplicationStatusExpired
	})).Return(nil).Once()

	env.ExecuteWorkflow(workflow.ApplicationOnboardingWorkflow, workflow.ApplicationWorkflowInput{
		ApplicationID: wfAppUUID4,
		UserID:        "24e78151-4b7a-41a7-af42-58e162dd0087",
		ProductCode:   "SAVINGS_REGULAR",
		AccountType:   "INDIVIDUAL",
		DraftTimeout:  48 * time.Hour,
	})

	require.True(t, env.IsWorkflowCompleted())
	require.NoError(t, env.GetWorkflowError())

	var result workflow.ApplicationWorkflowState
	require.NoError(t, env.GetWorkflowResult(&result))
	require.Equal(t, entity.ApplicationStatusExpired, result.Status)
	require.Equal(t, entity.StepExpired, result.CurrentStep)
	require.Equal(t, "DRAFT_EXPIRED", result.Reason)
	env.AssertExpectations(t)
}

func TestApplicationOnboardingWorkflow_ActivityFailurePropagates(t *testing.T) {
	var ts testsuite.WorkflowTestSuite
	env := ts.NewTestWorkflowEnvironment()

	var act *activity.ApplicationActivity
	env.OnActivity(act.UpdateApplicationStatus, mock.Anything, mock.Anything).
		Return(errors.New("database write failed"))

	env.RegisterDelayedCallback(func() {
		env.SignalWorkflow(workflow.SignalSubmitApplication, workflow.SubmitApplicationSignal{})
	}, time.Second)

	env.ExecuteWorkflow(workflow.ApplicationOnboardingWorkflow, workflow.ApplicationWorkflowInput{
		ApplicationID: wfAppUUID5,
		UserID:        "24e78151-4b7a-41a7-af42-58e162dd0088",
		ProductCode:   "SAVINGS_REGULAR",
		AccountType:   "INDIVIDUAL",
		DraftTimeout:  time.Hour,
	})

	require.True(t, env.IsWorkflowCompleted())
	require.Error(t, env.GetWorkflowError())
}

func TestExpireDraftApplicationsWorkflow(t *testing.T) {
	t.Run("expires stale drafts older than default 48 hours", func(t *testing.T) {
		var ts testsuite.WorkflowTestSuite
		env := ts.NewTestWorkflowEnvironment()

		var act *activity.ApplicationActivity
		env.OnActivity(act.ExpireStaleDraftApplications, mock.Anything, mock.Anything).
			Return(activity.ExpireStaleDraftsResult{
				ExpiredCount: 2,
				ExpiredIDs:   []string{wfAppUUID1, wfAppUUID2},
			}, nil).Once()

		env.ExecuteWorkflow(workflow.ExpireDraftApplicationsWorkflow, workflow.ExpireDraftWorkflowInput{})

		require.True(t, env.IsWorkflowCompleted())
		require.NoError(t, env.GetWorkflowError())

		var res workflow.ExpireDraftWorkflowResult
		require.NoError(t, env.GetWorkflowResult(&res))
		require.Equal(t, int64(2), res.ExpiredCount)
		require.Equal(t, []string{wfAppUUID1, wfAppUUID2}, res.ExpiredIDs)
		env.AssertExpectations(t)
	})

	t.Run("propagates activity error", func(t *testing.T) {
		var ts testsuite.WorkflowTestSuite
		env := ts.NewTestWorkflowEnvironment()

		var act *activity.ApplicationActivity
		env.OnActivity(act.ExpireStaleDraftApplications, mock.Anything, mock.Anything).
			Return(activity.ExpireStaleDraftsResult{}, errors.New("db error"))

		env.ExecuteWorkflow(workflow.ExpireDraftApplicationsWorkflow, workflow.ExpireDraftWorkflowInput{
			ExpiryDuration: 48 * time.Hour,
		})

		require.True(t, env.IsWorkflowCompleted())
		require.Error(t, env.GetWorkflowError())
	})
}
