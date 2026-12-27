package entity

type ApplicationStatus string

const (
	ApplicationStatusDraft     ApplicationStatus = "DRAFT"
	ApplicationStatusSubmitted ApplicationStatus = "SUBMITTED"
	ApplicationStatusApproved  ApplicationStatus = "APPROVED"
	ApplicationStatusRejected  ApplicationStatus = "REJECTED"
	ApplicationStatusExpired   ApplicationStatus = "EXPIRED"
)

func (s ApplicationStatus) IsValid() bool {
	switch s {
	case ApplicationStatusDraft,
		ApplicationStatusSubmitted,
		ApplicationStatusApproved,
		ApplicationStatusRejected,
		ApplicationStatusExpired:
		return true
	default:
		return false
	}
}

func (s ApplicationStatus) IsTerminal() bool {
	return s == ApplicationStatusApproved || s == ApplicationStatusRejected || s == ApplicationStatusExpired
}

// CanTransitionTo enforces valid application state machine transitions:
// DRAFT -> SUBMITTED | REJECTED | EXPIRED
// SUBMITTED -> APPROVED | REJECTED
func (s ApplicationStatus) CanTransitionTo(next ApplicationStatus) bool {
	switch s {
	case ApplicationStatusDraft:
		return next == ApplicationStatusSubmitted || next == ApplicationStatusRejected || next == ApplicationStatusExpired
	case ApplicationStatusSubmitted:
		return next == ApplicationStatusApproved || next == ApplicationStatusRejected
	default:
		return false
	}
}

type OnboardingStep string

const (
	StepStarted                  OnboardingStep = "STARTED"
	StepApplicantCompleted       OnboardingStep = "APPLICANT_COMPLETED"
	StepAddressCompleted         OnboardingStep = "ADDRESS_COMPLETED"
	StepFinancialCompleted       OnboardingStep = "FINANCIAL_COMPLETED"
	StepBeneficialOwnerCompleted OnboardingStep = "BENEFICIAL_OWNER_COMPLETED"
	StepKYCCompleted             OnboardingStep = "KYC_COMPLETED"
	StepSubmitted                OnboardingStep = "SUBMITTED"
	StepApproved                 OnboardingStep = "APPROVED"
	StepRejected                 OnboardingStep = "REJECTED"
	StepExpired                  OnboardingStep = "EXPIRED"
)

func (s OnboardingStep) IsValid() bool {
	switch s {
	case StepStarted,
		StepApplicantCompleted,
		StepAddressCompleted,
		StepFinancialCompleted,
		StepBeneficialOwnerCompleted,
		StepKYCCompleted,
		StepSubmitted,
		StepApproved,
		StepRejected,
		StepExpired:
		return true
	default:
		return false
	}
}
