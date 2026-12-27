# Application Service — Onboarding & Temporal State Machine Design

## Responsibilities

`application-service` manages bank account onboarding applications (`applications`, `applicants`, `addresses`, `financial_profiles`, `beneficial_owners`, `kyc_checks`) and orchestrates their lifecycle with Temporal.

---

## Onboarding Step Flow (Mapped to Client UX)

| UX Step | Method & Endpoint | Tables | Temporal State / Progress |
| --- | --- | --- | --- |
| **Step 3 — Resume Check** | `GET /api/v1/applications/current?user_id={uuid}` | Reads all | Returns active draft + `current_step` + `next_step` |
| **Step 4 — Start Application** | `POST /api/v1/applications` | `applications` (`DRAFT`) | Starts `ApplicationOnboardingWorkflow` (48h draft timer), `current_step=STARTED` |
| **Step 5 — Review Applicant** | `PUT /api/v1/applications/{id}/applicant` | `applicants` (upsert) | Signals `update-step` → `APPLICANT_COMPLETED` |
| **Step 6 — Verify Address** | `PUT /api/v1/applications/{id}/addresses` | `addresses` (replace) | Signals `update-step` → `ADDRESS_COMPLETED` |
| **Step 7 — Financial Profile** | `PUT /api/v1/applications/{id}/financial-profile` | `financial_profiles` (upsert) | Signals `update-step` → `FINANCIAL_COMPLETED` (`next_step`: `BENEFICIAL_OWNERS` if BO flag true, else `KYC_CHECKS`) |
| **Step 8 — Beneficial Owners** | `PUT /api/v1/applications/{id}/beneficial-owners` | `beneficial_owners` (replace) | Signals `update-step` → `BENEFICIAL_OWNER_COMPLETED` |
| **Step 9 — Consent & Selfie KYC** | `POST /api/v1/applications/{id}/kyc-checks` | `kyc_checks` (append, retriable `1:N`) | Signals `update-step` → `KYC_COMPLETED` |
| **Step 10 — Submit for Review** | `POST /api/v1/applications/{id}/submit` | `applications` (`SUBMITTED`, `submitted_at`) | Validates all required steps, signals `submit-application` (`DRAFT → SUBMITTED`) |
| **Inspect Application** | `GET /api/v1/applications/{id}` | Reads all | Returns full application state & progress |

---

## Draft Expiration (48 Hours)

Draft expiration is enforced by two complementary Temporal mechanisms:

1. **Per-Application Workflow Timer (`ApplicationOnboardingWorkflow`)**:
   - Each application starts a 48-hour draft timer (`temporal.draftExpiryHours: 48` in `config.json`).
   - If not submitted within 48 hours, the workflow transitions `DRAFT → EXPIRED` and persists the status to MySQL.
   - Submitting cancels the timer.
2. **Scheduled Temporal Cron Workflow (`expire-draft-applications-cron`)**:
   - Runs hourly (`temporal.expireDraftCron: "0 * * * *"`) executing `ExpireDraftApplicationsWorkflow`.
   - Sweeps MySQL for any `applications` with `status = 'DRAFT'` and `created_at < NOW() - 48h`, updates them to `EXPIRED`, and signals their corresponding Temporal workflows to close cleanly.
