# Identity Service — API & Session Design

Full OpenAPI 3.0.3 contract: [`openapi.yaml`](./openapi.yaml)

## Responsibilities

`identity-service` is the source of truth for:
1. **User Identity & Credentials** (`users`) — login identifiers, Argon2id/bcrypt password & transaction PIN hashes, lockout counters, and `customer_id` linkage.
2. **Session Control** (`sessions` + Redis) — short-lived JWT access tokens, rotating opaque refresh tokens, replay/reuse detection, and instant session revocation.
3. **Device Binding & MFA** (`user_devices`, `otp_verifications`) — trusted devices, biometric public keys, and OTP challenges.
4. **Security Audit Trail** (`identity_audit_logs`) — immutable log of auth, PIN, device, and revocation events.

---

## Token & Session Architecture

| Artifact | Format | Default TTL | Storage |
| --- | --- | --- | --- |
| **Access Token** | Signed JWT (`RS256` / `EdDSA`) | 15 min (`900s`) | Stateless + `jti`/`sid` revocation check in Redis |
| **Refresh Token** | 256-bit cryptographically random opaque token | 30 days (`2592000s`) | SHA-256 hash in MySQL `sessions` |
| **PIN Token** | Short-lived signed JWT (`purpose=pin_verify`, `action`) | 60 sec | Stateless (verified by `payment-service`) |
| **OTP Code** | 6-digit code | 5 min (`300s`) | HMAC/SHA-256 hash in `otp_verifications` + Redis rate limit |

### JWT Access Token Claims

```json
{
  "iss": "digibank-identity-service",
  "sub": "usr_01JH7W9C2M5Y8K1N3P4Q6R7S8T",
  "cid": "cust_01JH7W9C2M5Y8K1N3P4Q6R7S8T",
  "sid": "sess_01JH7WA0B1C2D3E4F5G6H7J8K9",
  "did": "dev_9f8e7d6c5b4a",
  "jti": "tok_01JH7WA0XYZ1234567890",
  "iat": 1798170000,
  "exp": 1798170900
}
```

### User Onboarding & Registration Flow

1. **User inputs `identifier`** (phone number or email):
   - `POST /api/v1/otp/send` (`target: identifier`, `channel: SMS | WHATSAPP | EMAIL`, `purpose: REGISTER`)
2. **Verify with OTP**:
   - `POST /api/v1/otp/verify` (`challenge_id`, `code`) → returns single-use `verification_token`
   - `POST /api/v1/auth/register` (`identifier`, `verification_token`) → creates user in `users` and returns initial JWT access + refresh tokens
   - `POST /api/v1/identity/device` (`verification_token` + `device` payload, with Bearer token) → binds & trusts the device in `user_devices`
3. **PIN creation**:
   - `POST /api/v1/identity/pin` (`pin`: 6 digits, Bearer auth) → stores `pin_hash` and sets `has_pin = true`
4. **Onboarding process — Application Creation**:
   - Client calls `application-service` (e.g. `POST /api/v1/applications`) using the Bearer JWT (`sub = user_id`) to start the bank registration application and KYC flow.
   - Once approved, `application-service` / `customer-service` calls `POST /internal/v1/users/{user_id}/link-customer` to link `customer_id`.

### Refresh Token Rotation & Reuse Detection

1. Each login creates a new `session_id` and `token_family_id`.
2. `POST /api/v1/auth/refresh` looks up `SHA-256(refresh_token)`:
   - If active and unexpired: generates a new refresh token, updates `refresh_token_hash` & `access_jti`, and returns the new token pair.
   - If the token belongs to an already-rotated or revoked token family: revokes **all** sessions with that `token_family_id` (`revoke_reason = TOKEN_REUSE_DETECTED`), marks them revoked in Redis, writes an audit log, and returns `401 Unauthorized`.

### Redis Key Layout

- `session:revoked:{session_id}` → `"1"` (TTL = remaining access token lifetime, e.g. 15 min) — enables O(1) revocation checks on `POST /internal/v1/tokens/introspect` or API Gateway middleware.
- `otp:rate:{purpose}:{target}` → resend cooldown & hourly send counter.
- `login:fail:{identifier}` → short-window brute-force throttling alongside DB `failed_login_attempts`.

---

## Endpoint Overview

### Public / Client (`/api/v1`)

| Method | Path | Auth | Purpose |
| --- | --- | --- | --- |
| `POST` | `/api/v1/otp/send` | None | Issue OTP (`REGISTER`, `LOGIN_MFA`, `DEVICE_BIND`, `RESET_PASSWORD`, `RESET_PIN`) |
| `POST` | `/api/v1/otp/verify` | None | Verify OTP and receive single-use `verification_token` |
| `POST` | `/api/v1/auth/register` | None | Register identity with `identifier` + `verification_token` and issue initial session tokens |
| `POST` | `/api/v1/identity/device` | OTP token / Bearer | Bind & trust a device after phone or email OTP verification |
| `POST` | `/api/v1/auth/login` | None | Login with `identifier` + 6-digit PIN; returns tokens (`200`) or MFA challenge (`202`) for untrusted devices |
| `POST` | `/api/v1/auth/login/mfa` | None | Complete MFA OTP login and optionally trust device |
| `POST` | `/api/v1/auth/refresh` | None | Rotate refresh token and issue new access token |
| `POST` | `/api/v1/auth/logout` | Bearer | Revoke current session |
| `POST` | `/api/v1/auth/logout-all` | Bearer | Revoke all active sessions for user |
| `GET` | `/api/v1/identity/me` | Bearer | Get current identity status (`customer_id`, `status`, `has_pin`, `mfa_enabled`) |
| `PUT` | `/api/v1/identity/password` | Bearer | Change password (revokes other sessions by default) |
| `POST` | `/api/v1/identity/password/reset` | None | Reset password using verified OTP token (revokes all sessions) |
| `POST` | `/api/v1/identity/pin` | Bearer | Create initial 6-digit login & transaction PIN |
| `PUT` | `/api/v1/identity/pin` | Bearer | Change existing 6-digit PIN |
| `POST` | `/api/v1/identity/pin/reset` | None | Reset forgotten 6-digit PIN using verified OTP token (revokes all sessions) |
| `POST` | `/api/v1/identity/pin/verify` | Bearer | Verify PIN and get 60s `pin_token` for `payment-service` |
| `GET` | `/api/v1/sessions` | Bearer | List active sessions |
| `DELETE` | `/api/v1/sessions/{session_id}` | Bearer | Revoke a specific session |
| `GET` | `/api/v1/devices` | Bearer | List registered devices |
| `DELETE` | `/api/v1/devices/{device_id}` | Bearer | Revoke a device and all its sessions |

### Internal Service-to-Service (`/internal/v1`) & System

| Method | Path | Caller | Purpose |
| --- | --- | --- | --- |
| `GET` | `/.well-known/jwks.json` | API Gateway / Services | Fetch public keys for JWT signature verification |
| `POST` | `/internal/v1/tokens/introspect` | API Gateway / Services | Live token + Redis/DB session revocation check |
| `GET` | `/internal/v1/users/{user_id}` | Internal services | Lookup identity summary |
| `POST` | `/internal/v1/users/{user_id}/link-customer` | `application-service` / `customer-service` | Link `customer_id` after bank onboarding approval |
| `POST` | `/internal/v1/users/{user_id}/sessions/revoke-all` | Fraud / Compliance / Admin | Force-revoke all sessions (and optionally lock account) |

---

## Kafka Events (Recommended Topics)

- `identity.user.registered` — emitted after `POST /api/v1/auth/register`
- `identity.session.revoked` — emitted on logout, logout-all, token reuse, or admin revocation
- `identity.account.locked` — emitted when failed login/PIN attempts trigger lockout
- `identity.password.changed` / `identity.pin.changed` — for notification/security alerts
