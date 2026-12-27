package workflow

import (
	"fmt"
	"time"

	"github.com/regiewby/digibank/application-service/internal/entity"
	"github.com/regiewby/digibank/application-service/internal/temporal/activity"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

const (
	SignalUpdateStep         = "update-step"
	SignalSubmitApplication  = "submit-application"
	SignalApproveApplication = "approve-application"
	SignalRejectApplication  = "reject-application"
	SignalExpireApplication  = "expire-application"

	QueryGetApplicationState = "get-application-state"

	DefaultDraftTimeout = 48 * time.Hour
)

type ApplicationWorkflowInput struct {
	ApplicationID string
	UserID        string
	ProductCode   string
	AccountType   string
	DraftTimeout  time.Duration
}

type ApplicationWorkflowState struct {
	ApplicationID string                   `json:"application_id"`
	UserID        string                   `json:"user_id"`
	Status        entity.ApplicationStatus `json:"status"`
	CurrentStep   entity.OnboardingStep    `json:"current_step"`
	Reason        string                   `json:"reason,omitempty"`
	UpdatedAt     time.Time                `json:"updated_at"`
}

type UpdateStepSignal struct {
	Step entity.OnboardingStep `json:"step"`
}

type SubmitApplicationSignal struct{}

type ApproveApplicationSignal struct{}

type RejectApplicationSignal struct {
	Reason string `json:"reason,omitempty"`
}

type ExpireApplicationSignal struct {
	Reason string `json:"reason,omitempty"`
}

// ApplicationOnboardingWorkflow orchestrates the onboarding application lifecycle as a state machine:
// DRAFT (STARTED -> APPLICANT -> ADDRESS -> FINANCIAL -> BENEFICIAL_OWNER -> KYC)
// -> SUBMITTED -> APPROVED | REJECTED, or DRAFT -> EXPIRED after 48 hours.
func ApplicationOnboardingWorkflow(ctx workflow.Context, input ApplicationWorkflowInput) (ApplicationWorkflowState, error) {
	logger := workflow.GetLogger(ctx)

	state := ApplicationWorkflowState{
		ApplicationID: input.ApplicationID,
		UserID:        input.UserID,
		Status:        entity.ApplicationStatusDraft,
		CurrentStep:   entity.StepStarted,
		UpdatedAt:     workflow.Now(ctx),
	}

	if err := workflow.SetQueryHandler(ctx, QueryGetApplicationState, func() (ApplicationWorkflowState, error) {
		return state, nil
	}); err != nil {
		return state, fmt.Errorf("register query handler: %w", err)
	}

	actCtx := workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 30 * time.Second,
		RetryPolicy: &temporal.RetryPolicy{
			InitialInterval:    time.Second,
			BackoffCoefficient: 2.0,
			MaximumInterval:    30 * time.Second,
			MaximumAttempts:    3,
		},
	})

	draftTimeout := input.DraftTimeout
	if draftTimeout <= 0 {
		draftTimeout = DefaultDraftTimeout
	}

	timerCtx, cancelDraftTimer := workflow.WithCancel(ctx)
	draftTimer := workflow.NewTimer(timerCtx, draftTimeout)
	draftTimerActive := true

	stepCh := workflow.GetSignalChannel(ctx, SignalUpdateStep)
	submitCh := workflow.GetSignalChannel(ctx, SignalSubmitApplication)
	approveCh := workflow.GetSignalChannel(ctx, SignalApproveApplication)
	rejectCh := workflow.GetSignalChannel(ctx, SignalRejectApplication)
	expireCh := workflow.GetSignalChannel(ctx, SignalExpireApplication)

	var act *activity.ApplicationActivity

	for !state.Status.IsTerminal() {
		var transitionErr error
		selector := workflow.NewSelector(ctx)

		selector.AddReceive(stepCh, func(c workflow.ReceiveChannel, _ bool) {
			var sig UpdateStepSignal
			c.Receive(ctx, &sig)

			if state.Status != entity.ApplicationStatusDraft || !sig.Step.IsValid() {
				logger.Warn("ignoring step update signal", "current_status", state.Status, "step", sig.Step)
				return
			}

			state.CurrentStep = sig.Step
			state.UpdatedAt = workflow.Now(ctx)
		})

		selector.AddReceive(submitCh, func(c workflow.ReceiveChannel, _ bool) {
			var sig SubmitApplicationSignal
			c.Receive(ctx, &sig)

			if !state.Status.CanTransitionTo(entity.ApplicationStatusSubmitted) {
				logger.Warn("ignoring submit signal in invalid state", "current_status", state.Status)
				return
			}

			now := workflow.Now(ctx)
			transitionErr = workflow.ExecuteActivity(actCtx, act.UpdateApplicationStatus, activity.UpdateApplicationStatusInput{
				ApplicationID: input.ApplicationID,
				Status:        entity.ApplicationStatusSubmitted,
				SubmittedAt:   &now,
			}).Get(ctx, nil)
			if transitionErr != nil {
				return
			}

			if draftTimerActive {
				cancelDraftTimer()
				draftTimerActive = false
			}
			state.Status = entity.ApplicationStatusSubmitted
			state.CurrentStep = entity.StepSubmitted
			state.UpdatedAt = now
		})

		selector.AddReceive(approveCh, func(c workflow.ReceiveChannel, _ bool) {
			var sig ApproveApplicationSignal
			c.Receive(ctx, &sig)

			if !state.Status.CanTransitionTo(entity.ApplicationStatusApproved) {
				logger.Warn("ignoring approve signal in invalid state", "current_status", state.Status)
				return
			}

			transitionErr = workflow.ExecuteActivity(actCtx, act.UpdateApplicationStatus, activity.UpdateApplicationStatusInput{
				ApplicationID: input.ApplicationID,
				Status:        entity.ApplicationStatusApproved,
			}).Get(ctx, nil)
			if transitionErr != nil {
				return
			}

			state.Status = entity.ApplicationStatusApproved
			state.CurrentStep = entity.StepApproved
			state.UpdatedAt = workflow.Now(ctx)
		})

		selector.AddReceive(rejectCh, func(c workflow.ReceiveChannel, _ bool) {
			var sig RejectApplicationSignal
			c.Receive(ctx, &sig)

			if !state.Status.CanTransitionTo(entity.ApplicationStatusRejected) {
				logger.Warn("ignoring reject signal in invalid state", "current_status", state.Status)
				return
			}

			transitionErr = workflow.ExecuteActivity(actCtx, act.UpdateApplicationStatus, activity.UpdateApplicationStatusInput{
				ApplicationID: input.ApplicationID,
				Status:        entity.ApplicationStatusRejected,
			}).Get(ctx, nil)
			if transitionErr != nil {
				return
			}

			if draftTimerActive {
				cancelDraftTimer()
				draftTimerActive = false
			}
			state.Status = entity.ApplicationStatusRejected
			state.CurrentStep = entity.StepRejected
			state.Reason = sig.Reason
			state.UpdatedAt = workflow.Now(ctx)
		})

		selector.AddReceive(expireCh, func(c workflow.ReceiveChannel, _ bool) {
			var sig ExpireApplicationSignal
			c.Receive(ctx, &sig)

			if !state.Status.CanTransitionTo(entity.ApplicationStatusExpired) {
				logger.Warn("ignoring expire signal in invalid state", "current_status", state.Status)
				return
			}

			transitionErr = workflow.ExecuteActivity(actCtx, act.UpdateApplicationStatus, activity.UpdateApplicationStatusInput{
				ApplicationID: input.ApplicationID,
				Status:        entity.ApplicationStatusExpired,
			}).Get(ctx, nil)
			if transitionErr != nil {
				return
			}

			if draftTimerActive {
				cancelDraftTimer()
				draftTimerActive = false
			}
			reason := sig.Reason
			if reason == "" {
				reason = "DRAFT_EXPIRED"
			}
			state.Status = entity.ApplicationStatusExpired
			state.CurrentStep = entity.StepExpired
			state.Reason = reason
			state.UpdatedAt = workflow.Now(ctx)
		})

		if draftTimerActive {
			selector.AddFuture(draftTimer, func(f workflow.Future) {
				if err := f.Get(ctx, nil); err != nil {
					return
				}
				if state.Status != entity.ApplicationStatusDraft {
					return
				}

				transitionErr = workflow.ExecuteActivity(actCtx, act.UpdateApplicationStatus, activity.UpdateApplicationStatusInput{
					ApplicationID: input.ApplicationID,
					Status:        entity.ApplicationStatusExpired,
				}).Get(ctx, nil)
				if transitionErr != nil {
					return
				}

				draftTimerActive = false
				state.Status = entity.ApplicationStatusExpired
				state.CurrentStep = entity.StepExpired
				state.Reason = "DRAFT_EXPIRED"
				state.UpdatedAt = workflow.Now(ctx)
			})
		}

		selector.Select(ctx)
		if transitionErr != nil {
			return state, transitionErr
		}
	}

	return state, nil
}
